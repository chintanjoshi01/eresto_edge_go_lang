package server // Ensure this matches your package name (e.g., 'server')

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

// Client represents a connected captain device via WebSocket.
// It includes the actual connection, session details, and a channel for sending messages.
type Client struct {
	Conn      *websocket.Conn // The actual WebSocket connection
	SessionID int64           // From captain_master table, unique per session
	UserID    int             // User ID associated with the session
	ProductID int             // Product ID (e.g., 1 for Captain App, 8 for Kitchen App)
	send      chan []byte     // Buffered channel for outbound messages to this specific client
}

// ConnectionManager safely manages all active client WebSocket connections.
type ConnectionManager struct {
	clients            map[int64]*Client         // Primary lookup by session_id
	clientsByUserID    map[int]map[int64]*Client // UserID -> map of active sessions for that user
	clientsByProductID map[int]map[int64]*Client // ProductID -> map of active sessions for that product type
	mu                 sync.RWMutex              // Mutex to protect concurrent access to all maps
}

// NewConnectionManager creates and returns a new ConnectionManager instance.
func NewConnectionManager() *ConnectionManager {
	return &ConnectionManager{
		clients:            make(map[int64]*Client),
		clientsByUserID:    make(map[int]map[int64]*Client),
		clientsByProductID: make(map[int]map[int64]*Client),
	}
}

// Add registers a new client connection in the manager.
// It also organizes clients by UserID and ProductID for targeted communication.
func (m *ConnectionManager) Add(client *Client) {
	m.mu.Lock() // Acquire a write lock to modify maps
	defer m.mu.Unlock()

	m.clients[client.SessionID] = client // Add to primary map

	// Add to UserID specific map
	if _, ok := m.clientsByUserID[client.UserID]; !ok {
		m.clientsByUserID[client.UserID] = make(map[int64]*Client)
	}
	m.clientsByUserID[client.UserID][client.SessionID] = client

	// Add to ProductID specific map
	if _, ok := m.clientsByProductID[client.ProductID]; !ok {
		m.clientsByProductID[client.ProductID] = make(map[int64]*Client)
	}
	m.clientsByProductID[client.ProductID][client.SessionID] = client

	log.Printf("Client registered. Session ID: %d, User ID: %d, Product ID: %d. Total clients: %d", client.SessionID, client.UserID, client.ProductID, len(m.clients))
}

// Remove unregisters a client connection from the manager.
// It cleans up entries from all relevant maps.
func (m *ConnectionManager) Remove(sessionID int64) {
	m.mu.Lock() // Acquire a write lock
	defer m.mu.Unlock()

	if client, ok := m.clients[sessionID]; ok {
		// Remove from primary map
		delete(m.clients, sessionID)

		// Remove from UserID specific map
		if userClients, ok := m.clientsByUserID[client.UserID]; ok {
			delete(userClients, sessionID)
			if len(userClients) == 0 { // Clean up empty user map
				delete(m.clientsByUserID, client.UserID)
			}
		}

		// Remove from ProductID specific map
		if productClients, ok := m.clientsByProductID[client.ProductID]; ok {
			delete(productClients, sessionID)
			if len(productClients) == 0 { // Clean up empty product map
				delete(m.clientsByProductID, client.ProductID)
			}
		}
		log.Printf("Client removed. Session ID: %d. Total clients: %d", sessionID, len(m.clients))
	}
}

// GetClient retrieves a client by its session ID.
func (m *ConnectionManager) GetClient(sessionID int64) *Client {
	m.mu.RLock() // Acquire a read lock
	defer m.mu.RUnlock()
	return m.clients[sessionID]
}

// sendToClientChannel is a helper to safely send a marshaled message to a client's channel.
func sendToClientChannel(client *Client, data []byte) {
	select {
	case client.send <- data: // Attempt to send message to the client's buffered channel
		// Message successfully queued
	default:
		// If the channel buffer is full, it means the client is not reading fast enough.
		// We drop the message to prevent blocking the sender.
		// You might consider closing the connection here if this happens too often.
		log.Printf("Client %d (%s) send buffer is full, dropping message. Conn might be slow or broken.", client.SessionID, client.Conn.RemoteAddr())
	}
}

// SendToUser sends a message to all connections for a specific user ID.
func (m *ConnectionManager) SendToUser(userID int, message interface{}) {
	m.mu.RLock() // Acquire a read lock
	defer m.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message for user %d: %v", userID, err)
		return
	}

	if userClients, ok := m.clientsByUserID[userID]; ok {
		log.Printf("Sending message to user %d (%d connections).", userID, len(userClients))
		for _, client := range userClients {
			go sendToClientChannel(client, data) // Use goroutine to not block for each client
		}
	} else {
		log.Printf("User %d is not currently connected.", userID)
	}
}

// SendToProduct sends a message to all connections for a specific product ID (e.g., all Captain apps).
func (m *ConnectionManager) SendToProduct(productID int, message interface{}) {
	m.mu.RLock() // Acquire a read lock
	defer m.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message for product %d: %v", productID, err)
		return
	}

	if productClients, ok := m.clientsByProductID[productID]; ok {
		log.Printf("Sending message to product %d (%d connections).", productID, len(productClients))
		for _, client := range productClients {
			go sendToClientChannel(client, data) // Use goroutine to not block for each client
		}
	} else {
		log.Printf("No clients connected for product ID %d.", productID)
	}
}

// Broadcast sends a message to all connected clients regardless of user or product.
func (m *ConnectionManager) Broadcast(message interface{}) {
	m.mu.RLock() // Acquire a read lock
	defer m.mu.RUnlock()

	log.Printf("Broadcasting message to %d clients.", len(m.clients))

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling broadcast message: %v", err)
		return
	}

	for _, client := range m.clients {
		go sendToClientChannel(client, data) // Use goroutine to not block for each client
	}
}

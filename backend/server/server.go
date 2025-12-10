package server // Ensure this matches your package name (e.g., 'server')

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"eresto_pos/backend/config"
	"eresto_pos/backend/controllers"
	"eresto_pos/backend/database"
	"eresto_pos/backend/database/models"
	"eresto_pos/backend/print_pdf"
	"eresto_pos/backend/services"
	"eresto_pos/backend/utils"
)

// --- Constants for WebSocket operation and Product IDs ---
const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 25 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10 //54s

	//maxConnections = 4 // Define the maximum number of allowed connections

	// Define Product IDs (these should match what your Android apps send)
	ProductIDCaptain = 6 // Example Product ID for Captain App
	ProductIDKitchen = 7 // Example Product ID for Kitchen App
)

var ISDT = 0
var NoOfCaptains = 0
var NoOfKds = 0

// SendEventFn is a type for the callback function used for UI updates or other internal events.
type SendEventFn func(event string, payload interface{})

// Global instance of the connection Manager.
// This allows other parts of your server to easily access connected clients.
var Manager = NewConnectionManager()

// upgrader configures the WebSocket connection parameters.
// CheckOrigin is set to true for development convenience.
// IMPORTANT: For production, you should restrict this to your actual Android app's origin
// or specific allowed domains for security (CORS/CSRF protection).
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Global variable to hold the HTTP server instance and its cancellation context
// This allows other parts of your application to trigger shutdown.
var (
	httpServer      *http.Server
	shutdownContext context.Context
	shutdownCancel  context.CancelFunc // Function to call to trigger shutdown
	serverMu        sync.Mutex         // Protects httpServer and shutdown related variables
)

// StartWebSocketServer sets up the HTTP server to listen for WebSocket upgrade requests.
func StartWebSocketServer(sendFn SendEventFn) { // NEW: Pass Wails appCtx
	serverMu.Lock()
	if httpServer != nil {
		serverMu.Unlock()
		log.Println("WebSocket server already running.")
		return // Server already started
	}
	serverMu.Unlock()

	fmt.Println("Starting WebSocket Server Function")
	log.Printf("Starting WebSocket Server Function")

	ip, err := services.GetOutboundIP()
	if err != nil {
		log.Fatalf("Error getting IP address: %v", err)
	}

	port := fmt.Sprintf("%v", config.AppConfigInstance.Port)
	address := fmt.Sprintf("%s:%s", ip, port)

	// Create a new context for the server's lifecycle that can be canceled
	var cancel context.CancelFunc
	shutdownContext, cancel = context.WithCancel(context.Background()) // Link to app context if desired
	shutdownCancel = cancel

	mux := http.NewServeMux() // Use a new ServeMux
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleWebSocketConnection(w, r, database.DB, sendFn)
	})

	httpServer = &http.Server{
		Addr:    ":" + port, // Bind to all interfaces on the specified port
		Handler: mux,        // Use our custom mux
	}

	log.Printf("Listening for WebSocket connections on ws://%s/ws", address)

	config.StartTCPServer = true
	sendFn("serverUpdate", map[string]string{
		"action": "SKT200",
		"status": "1",
	})

	userInfos, err := models.GetUserInfos(database.DB)
	if err != nil {
		log.Printf("Error user infos get time : %v", err)
	}

	fmt.Println("userInfos data get :::", userInfos)

	err = deleteMsgIds(database.DB)
	if err != nil {
		log.Printf("ERROR: Delete MsgIDs time : %v", err)
	}

	ISDT = userInfos.Isdt
	NoOfCaptains = userInfos.NoOfCaptains
	NoOfKds = userInfos.NoOfKds

	log.Println("ISDT: ", ISDT, ", NoOfCaptains: ", NoOfCaptains, ", NoOfKDS: ", NoOfCaptains)

	// Start the HTTP server in a goroutine so it doesn't block StartWebSocketServer
	go func() {
		log.Printf("WebSocket HTTP server starting on %s...", httpServer.Addr)
		err := httpServer.ListenAndServe()
		if err != nil && err != http.ErrServerClosed { // http.ErrServerClosed is expected during graceful shutdown
			config.StartTCPServer = false
			log.Printf("Error #041 starting WebSocket server: %v", err)
			sendFn("serverUpdate", map[string]string{
				"action": "E041",
				"status": "0",
				"error":  err.Error(),
			})
		}
		log.Println("WebSocket HTTP server stopped.")
		// Ensure cleanup logic if server stops unexpectedly
		config.StartTCPServer = false
		// Also ensure all client connections are closed if the server somehow dies
		CloseAllClientConnections() // Call this if server stops
	}()
}

// StopWebSocketServer gracefully shuts down the HTTP server and closes all client connections.
// This is the function you should call to stop the server.
func StopWebSocketServer() {
	serverMu.Lock()
	if httpServer == nil {
		serverMu.Unlock()
		log.Println("WebSocket server not running, nothing to stop.")
		return
	}
	serverMu.Unlock()

	log.Println("Attempting to gracefully shut down WebSocket HTTP server...")

	// 1. First, signal all client connections to close.
	// This helps ensure client-side cleanup and prevents read/write errors during server shutdown.
	CloseAllClientConnections() // This should send close messages to clients

	// 2. Trigger the server's shutdown context.
	if shutdownCancel != nil {
		shutdownCancel() // Cancel the context associated with the server
	}

	// 3. Initiate the graceful shutdown of the HTTP server.
	// This gives active requests time to complete.
	// Set a timeout for the shutdown process.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := httpServer.Shutdown(shutdownCtx)
	if err != nil {
		log.Printf("Error during WebSocket HTTP server shutdown: %v", err)
		// If shutdown timed out, force close immediately.
		httpServer.Close()
	}

	serverMu.Lock()
	httpServer = nil // Clear the server instance
	shutdownContext = nil
	shutdownCancel = nil
	serverMu.Unlock()

	config.StartTCPServer = false
	log.Println("WebSocket HTTP server successfully stopped and resources cleaned up.")
}

// handleWebSocketConnection manages a single WebSocket client connection.
// This function acts as the "read pump" for the client.
func handleWebSocketConnection(w http.ResponseWriter, r *http.Request, db *sql.DB, sendFn SendEventFn) {
	// Upgrade the HTTP request to a WebSocket connection.
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade HTTP connection to WebSocket: %v", err)
		return
	}
	log.Printf("Received WebSocket connection from %s", conn.RemoteAddr().String())

	// Create a new client instance. This 'client' object will live for the duration of this connection.
	// The buffered channel 'send' is used to queue outgoing messages.
	client := &Client{
		Conn: conn,
		send: make(chan []byte, 256), // 256 is a reasonable buffer size; adjust as needed.
	}

	// This ensures client resources are properly cleaned up when this goroutine exits.
	defer func() {
		log.Printf("DEBUG: Defer for connection %s started. Client SessionID: %d, UserID: %d", conn.RemoteAddr().String(), client.SessionID, client.UserID) // ADD THIS
		if client.SessionID != 0 {
			log.Printf("DEBUG: Defer for client %s (Session %d) running cleanup actions.", conn.RemoteAddr().String(), client.SessionID) // ADD THIS
			Manager.Remove(client.SessionID)
			if _, err := db.Exec("DELETE FROM captain_master WHERE session_id = ?", client.SessionID); err != nil {
				log.Printf("Failed to delete DB session %d for disconnected user %d: %v", client.SessionID, client.UserID, err)
			}
			sendFn("serverUpdate", map[string]string{"action": "8", "user_id": fmt.Sprintf("%d", client.UserID)})
			log.Printf("Cleaned up session %d for disconnected client %s.", client.SessionID, conn.RemoteAddr().String())
		} else { // ADD THIS BLOCK
			log.Printf("DEBUG: Defer for client %s (not logged in) skipping session-specific cleanup.", conn.RemoteAddr().String())
		}
		client.Conn.Close()
		log.Printf("WebSocket connection from %s closed.", client.Conn.RemoteAddr().String())
	}()

	// Launch the 'writePump' goroutine. This will handle all outgoing messages and PINGs.
	go client.writePump()

	// This loop continuously reads incoming messages from the client.
	client.Conn.SetReadLimit(256 * 1024) // Maximum message size allowed.
	/* client.Conn.SetReadDeadline(time.Now().Add(pongWait)) // Set initial read deadline.
	client.Conn.SetPongHandler(func(string) error {       // Handler to reset deadline on PONG.
		client.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	}) */ //111125 DELETE For Commect this code

	for {
		// ReadMessage automatically handles WebSocket framing (knowing where one message ends).
		mt, message, err := client.Conn.ReadMessage()
		if err != nil {
			// This block catches connection errors, client disconnects, and read timeouts.
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Error (unexpected WebSocket close) from %s: %v", client.Conn.RemoteAddr().String(), err)
			} else {
				log.Printf("WebSocket client %s disconnected: %v", client.Conn.RemoteAddr().String(), err)
			}
			break // Exit the loop, which triggers the defer block for cleanup.
		}

		// Only process text messages (typically JSON).
		if mt != websocket.TextMessage {
			log.Printf("Received non-text message type %d from %s, ignoring.", mt, client.Conn.RemoteAddr().String())
			continue
		}

		line := string(message)
		log.Printf("Received data: %s", line)

		var incomingMessage models.IncomingMessage
		if err := json.Unmarshal([]byte(line), &incomingMessage); err != nil {
			log.Printf("Error parsing JSON from %s: %v. Raw data: %s", client.Conn.RemoteAddr().String(), err, line)
			sendErrorResponse(client, "Error parsing JSON data") // Send error back to this client
			continue
		}

		log.Printf("=====> Incoming Action: %d, From User: %d, Device: %s, Product: %d", incomingMessage.Action, incomingMessage.UserID, incomingMessage.DeviceId, incomingMessage.ProductId)

		// after unmarshalling 'incomingMessage'
		msgID := incomingMessage.MsgID // string; Captain must always send for mutating ops

		isMutating := func(action int) bool {
			switch action {
			/* case 2, 4, 7, 51, 52, 53, 54:
			return true */
			case 3, 5, 6, 55, 56: // AddKOT, CloseOrder, EditKOT, UpdateKitchenItemStatus, ReprintKOT (if you consider it mutating)
				return true
			default:
				return false
			}
		}

		if isMutating(incomingMessage.Action) {
			seen, err := seenMsgID(db, msgID)
			if err != nil {
				log.Printf("dedupe check failed: %v", err)
				var ack models.OutgoingMessage
				ack.Pa = "0"
				ack.PV = "Server error (dedupe)"
				ack.Status = true
				ack.AckMsgId = msgID
				ack.ReceivedAt = time.Now().UnixMilli()
				sendResponseToClient(client, ack)
				//sendErrorResponse(client, "Server error (dedupe)")
				return
			}
			if seen {
				var ack models.OutgoingMessage
				ack.Pa = strconv.Itoa(incomingMessage.Action)
				ack.Status = true
				ack.AckMsgId = msgID
				ack.ReceivedAt = time.Now().UnixMilli()
				sendResponseToClient(client, ack)
				return
				/* var ack models.OutgoingMessage
				ack.Pa = "1001"
				ack.AckMsgId = msgID
				ack.ReceivedAt = time.Now().UnixMilli()
				sendResponseToClient(client, ack) */
			}
		}

		var outgoingMessage models.OutgoingMessage
		lastSync := time.Now().Format("2006-01-02 15:04:05")

		// --- Use a switch statement for cleaner action handling ---
		switch incomingMessage.Action {
		case 1: // CONNECT (Login)
			// handleAction1Connect will populate the 'client' object's SessionID, UserID, ProductID
			// and return the appropriate OutgoingMessage.
			newlyLoggedInClient, resp := handleAction1Connect(db, &incomingMessage, client, lastSync)
			if newlyLoggedInClient != nil {
				// The client object itself is updated by reference within handleAction1Connect,
				// so we just confirm it's not nil and then add it to the Manager.
				Manager.Add(client) // Add to the Manager AFTER all client details are set
			}
			outgoingMessage = resp

		case 2: // GET_TABLE (Fetch table statuses)
			outgoingMessage = handleAction2GetTables(db, &incomingMessage, lastSync)

		case 3: // Add KOT (Kitchen Order Ticket)
			outgoingMessage = handleAction3AddKOT(db, &incomingMessage, lastSync, client)
		case 4: // GET_TABLE_ORDER (Fetch order details for a table)
			outgoingMessage = handleAction4GetTableOrder(db, &incomingMessage, lastSync)

		case 5: // CLOSE_ORDER (Change table status to billed/closed)
			outgoingMessage = handleAction5CloseOrder(db, &incomingMessage, lastSync)
			if outgoingMessage.Pa == "5" { // If close order was successful

			}
		case 6: // Edit KOT (Kitchen Order Ticket)
			outgoingMessage = handleAction6EditKOT(db, &incomingMessage, client, lastSync)
			if outgoingMessage.Pa == "6" { // If KOT was successful
			}
		case 7: // Get Table Invoice
			outgoingMessage = handleAction7GetTableInvoice(db, &incomingMessage, lastSync)
			if outgoingMessage.Pa == "7" { // If fetching invoice was successful
				//sendFn("serverUpdate", map[string]string{"action": fmt.Sprintf("%d", incomingMessage.Action)})
			}
		case 8: // LOGOUT
			outgoingMessage = handleAction8Logout(db, &incomingMessage)
		case 9: // GET CUSTOMER DETAILS
			outgoingMessage = handleAction9GetCustomerDetails(db, &incomingMessage, lastSync)

		case 51: // Fetch Pending Items (Kitchen View)
			outgoingMessage = handleAction51GetKitchenPendingItems(db, &incomingMessage, lastSync)

		case 52: // Fetch Delivered Items (Kitchen View)
			outgoingMessage = handleAction52GetKitchenDeliveredItems(db, &incomingMessage, lastSync)

		case 53: // Fetch Deleted Items (Kitchen View)
			outgoingMessage = handleAction53GetKitchenDeletedItems(db, &incomingMessage, lastSync)

		case 54: // Fetch Invoice wise KOT Items (Kitchen View)
			outgoingMessage = handleAction54GetActiveItemsKotWise(db, &incomingMessage, lastSync)

		case 55: // Update Kitchen Item Status
			outgoingMessage = handleAction55UpdateKitchenItemStatus(db, &incomingMessage, lastSync, sendFn)
		case 56: // Re-Print Kitchen KOT
			outgoingMessage = handleAction56ReprintKitchenKOT(db, &incomingMessage, lastSync)

		case 90: // HEARTBEAT
			// nothing to do; liveness is updated by 'lastSeen = time.Now()'
			outgoingMessage = models.OutgoingMessage{Pa: "90", Status: true}
		default:
			log.Printf("WARNING: Received unknown action %d from %s", incomingMessage.Action, client.Conn.RemoteAddr().String())
			outgoingMessage = models.OutgoingMessage{
				Pa: "0",
				PV: "Unknown action provided. Please Refresh after try.",
			}
		}

		if isMutating(incomingMessage.Action) && outgoingMessage.Status {
			if err := markMsgID(db, msgID); err != nil {
				log.Printf("ERROR: dedupe mark failed for %s: %v", msgID, err)
				// do not fail the flow; client will retry and we'll catch it again
			}
			outgoingMessage.AckMsgId = msgID
			outgoingMessage.ReceivedAt = time.Now().UnixMilli()
		}

		// Send the response message back to the client via its 'send' channel.
		sendResponseToClient(client, outgoingMessage)

		switch outgoingMessage.Pa {
		case "1":
			sendFn("serverUpdate", map[string]string{"action": fmt.Sprintf("%d", incomingMessage.Action), "user_id": fmt.Sprintf("%d", client.UserID)})
		case "3":
			// If KOT was successful
			// Notify all Captain apps (product type 1) about updated table statuses
			NotifyCaptainsOfTableUpdate(db)
			// Notify all Kitchen apps (product type 8) about updated kitchen items
			NotifyCaptainsOfKitchenItemUpdate(db)
			sendFn("serverUpdate", map[string]string{"action": fmt.Sprintf("%d", incomingMessage.Action)})
		case "5":
			// Notify all Captain apps (product type 1) about updated table statuses
			NotifyCaptainsOfTableUpdate(db)
			// Notify all Kitchen apps (product type 8) about updated kitchen items
			NotifyCaptainsOfKitchenItemUpdate(db)
			sendFn("serverUpdate", map[string]string{"action": fmt.Sprintf("%d", incomingMessage.Action)})
		case "6":
			// Notify all Captain apps (product type 1) about updated table statuses
			NotifyCaptainsOfTableUpdate(db)
			// Notify all Kitchen apps (product type 8) about updated kitchen items
			NotifyCaptainsOfKitchenItemUpdate(db)
			sendFn("serverUpdate", map[string]string{"action": fmt.Sprintf("%d", incomingMessage.Action)})
		case "8":
			// On successful logout, trigger manual cleanup for this client
			// The defer block handles Manager.Remove and DB DELETE.
			// We still send the success message before exiting the goroutine.
			Manager.Remove(client.SessionID)
			if _, err := db.Exec("DELETE FROM captain_master WHERE session_id = ?", client.SessionID); err != nil {
				log.Printf("Failed to delete DB session %d for disconnected user %d: %v", client.SessionID, client.UserID, err)
			}
			sendFn("serverUpdate", map[string]string{"action": "8", "user_id": fmt.Sprintf("%d", client.UserID)})
		case "55":
			if m, ok := outgoingMessage.PV.(map[string]interface{}); ok {
				if status, ok := m["status"].(bool); ok && status {
					// Notify all Kitchen apps (product type 8) about updated kitchen items
					NotifyCaptainsOfKitchenItemUpdate(db)
					sendFn("serverUpdate", map[string]string{"action": fmt.Sprintf("%d", incomingMessage.Action)})
				}
			}
		}
	}
	// The loop breaks on error or disconnect, and the defer block handles final cleanup.
}

// --- writePump: Handles all outgoing messages and PING heartbeats for a single client ---
// This runs in a separate goroutine for each client.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod) // Timer for sending PINGs
	defer func() {
		ticker.Stop()
		c.Conn.Close() // Close the connection (will cause readPump to exit)
		close(c.send)  // Close the send channel
	}()

	for {
		select {
		case message, ok := <-c.send: // Received an outgoing message from the main handler
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait)) // Set write deadline
			if !ok {                                           // The 'send' channel was closed (meaning the client is disconnecting)
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return // Exit writePump
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("Error writing message to client %s: %v", c.Conn.RemoteAddr(), err)
				return // Exit writePump on write error
			}
		case <-ticker.C: // Time to send a PING heartbeat
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait)) // Set write deadline for PING
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("Error sending PING to client %s: %v", c.Conn.RemoteAddr(), err)
				return // Exit writePump on PING error
			}
			log.Printf("DEBUG: Sent PING to client %s", c.Conn.RemoteAddr()) // ADD THIS
		}
	}
}

// CloseClientConnection manually closes a specific client's WebSocket connection.
// It removes the client from the Manager and attempts to send a close message.
func CloseClientConnection(sessionID int64) error {
	client := Manager.GetClient(sessionID)
	if client == nil {
		return fmt.Errorf("client with session ID %d not found", sessionID)
	}

	outgoingMessage := models.OutgoingMessage{
		Pa:     "8",
		Status: true,
	}
	sendResponseToClient(client, outgoingMessage)
	// Send a close message to the client, then close the underlying connection.
	// This will cause the client's readPump and writePump goroutines to exit gracefully.
	err := client.Conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "Manual server-side close"))
	if err != nil {
		log.Printf("Error sending close message to client %s (Session %d): %v", client.Conn.RemoteAddr(), sessionID, err)
		// Even if sending close message fails, proceed to close the connection to ensure cleanup.
	}

	// Closing the connection will trigger the defer in handleWebSocketConnection.
	// We call Manager.Remove explicitly here as well, to ensure state is consistent,
	// but the defer will also call it. Redundant call won't harm.
	Manager.Remove(sessionID) // This also closes client.send channel
	if _, err := database.DB.Exec("DELETE FROM captain_master WHERE session_id = ?", sessionID); err != nil {
		log.Printf("Failed to delete DB session %d for disconnected user %d: %v", client.SessionID, client.UserID, err)
	}
	// Explicitly close the connection (if not already closed by the remote peer after receiving CloseMessage)
	return client.Conn.Close()
}

func CloseClientConnectionByUserID(userID int) error {
	var sessionID int64
	query := "SELECT session_id FROM captain_master WHERE user_id = ?"
	err := database.DB.QueryRow(query, userID).Scan(&sessionID)

	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("INFO: UserID %d not found in captain_master, no WebSocket connection to close.", userID)
			return nil // Not an error if user simply has no active session
		}
		return fmt.Errorf("failed to query session_id for UserID %d from captain_master: %w", userID, err)
	}
	return CloseClientConnection(sessionID)
}

// CloseAllClientConnections gracefully closes all active WebSocket connections.
// This is suitable for application shutdown.
func CloseAllClientConnections() {
	log.Println("Attempting to gracefully close all WebSocket client connections.")

	// Get all client IDs to avoid iterating over a map being modified
	sessionIDs := []int64{}
	Manager.mu.RLock() // Acquire read lock to safely read client IDs
	for id := range Manager.clients {
		sessionIDs = append(sessionIDs, id)
	}
	Manager.mu.RUnlock()

	for _, sessionID := range sessionIDs {
		log.Printf("Closing connection for Session ID: %d", sessionID)
		err := CloseClientConnection(sessionID) // Use the individual close function
		if err != nil {
			log.Printf("Error closing client connection %d: %v", sessionID, err)
		}
	}
	log.Println("All WebSocket client connections closure attempt complete. ", config.StartTCPServer)
}

// --- Helper Functions ---

// sendErrorResponse marshals an error message and sends it via the client's channel.
func sendErrorResponse(client *Client, message string) {
	errMessage := models.OutgoingMessage{
		Pa: "0",
		PV: map[string]interface{}{
			"error": 1,
			"msg":   message,
		},
	}
	sendResponseToClient(client, errMessage)
}

// sendResponseToClient marshals a generic OutgoingMessage and sends it via the client's channel.
func sendResponseToClient(client *Client, msg models.OutgoingMessage) {
	responseData, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Error marshaling response for client %s: %v", client.Conn.RemoteAddr(), err)
		return
	}
	log.Printf("DEBUG: Sending response to client %s: %s", client.Conn.RemoteAddr(), string(responseData)) // ADD THIS
	sendToClientChannel(client, responseData)                                                              // Use the Manager's safe send helper
}

// --- Action Handlers (Your existing logic, adapted to new Client and types) ---

func seenMsgID(db *sql.DB, id string) (bool, error) {
	if id == "" {
		return false, nil
	}
	var exists int
	err := db.QueryRow(`SELECT 1 FROM ws_msg_dedupe WHERE msg_id = ?`, id).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func markMsgID(db *sql.DB, id string) error {
	if id == "" {
		return nil
	}
	_, err := db.Exec(`INSERT OR IGNORE INTO ws_msg_dedupe (msg_id) VALUES (?)`, id)
	return err
}

func deleteMsgIds(db *sql.DB) error {
	//_, err := db.Exec(`DELETE FROM ws_msg_dedupe WHERE received_at < strftime('%Y-%m-%d %H:%M:%f','now','-2 hours')`)
	_, err := db.Exec(`DELETE FROM ws_msg_dedupe WHERE received_at < strftime('%Y-%m-%d %H:%M:%f','now','-90  ')`)
	if err != nil {
		return fmt.Errorf("failed to delete old messages from ws_msg_dedupe: %w", err) // More descriptive error
	}
	return nil
}

// handleAction1Connect handles the CONNECT (login) action.
// It populates the provided *Client object with session details upon successful login.
func handleAction1Connect(db *sql.DB, msg *models.IncomingMessage, client *Client, lastSync string) (*Client, models.OutgoingMessage) {
	if msg.ProductId != ProductIDCaptain && msg.ProductId != ProductIDKitchen {
		log.Println("WARNING INFO: Unauthorized Device access.")
		return nil, models.OutgoingMessage{Pa: "0", PV: "Unauthorized Device access."}
	}

	if msg.ProductId == ProductIDKitchen && config.IsDT != 1 {
		log.Println("WARNING INFO: Not Access of Kitchen App for this restaurant.")
		return nil, models.OutgoingMessage{Pa: "0", PV: "Not Access of Kitchen App for this restaurant."}
	}

	if !models.CheckUserExists(db, msg.UserID) {
		log.Println("WARNING INFO: NThe User ID doesn't exist in the users master table.")
		return nil, models.OutgoingMessage{Pa: "0", PV: "The User ID doesn't exist in the users master table."}
	}

	userDetails, err := models.GetUserById(db, msg.UserID)
	if err != nil {
		log.Println("WARNING INFO: NThe User ID doesn't exist in the users master table.", err)
		return nil, models.OutgoingMessage{Pa: "0", PV: "The User ID doesn't exist in the users master table."}
	}

	if msg.ProductId == ProductIDCaptain && userDetails.Aa == 2 {
		log.Println("WARNING INFO: The user does not have access of Captain App.")
		return nil, models.OutgoingMessage{Pa: "0", PV: "The user does not have access of Captain App."}
	}

	if msg.ProductId == ProductIDKitchen && userDetails.Aa == 1 {
		log.Println("WARNING INFO: The user does not have access of Kitchen App.")
		return nil, models.OutgoingMessage{Pa: "0", PV: "The user does not have access of Kitchen App."}
	}

	log.Println("ISDT: ", config.IsDT, "ProductIDCaptain: ", ProductIDCaptain, ", NoOfCaptains: ", NoOfCaptains, ", NoOfKDS: ", NoOfCaptains)

	VersionResponse := models.VersionCheckResponse{
		Success:  true,
		Message:  "This versions available for this Testing.",
		Data:     nil,
		IsNewer:  false,
		IsForced: false,
	}
	if msg.Version != "6.0.0.0" && msg.Version != "7.0.0.0" {
		VersionResponse, err = models.CheckCaptainVersion(db, msg.Version, msg.ProductId)
		if err != nil {
			log.Println("Error Captain App Version Check time: ", err)
			return nil, models.OutgoingMessage{Pa: "0", PV: "Server error Captain App Version."}
		}
	}

	//sessionCount, err := models.CountSessionIDs(db)
	sessionCount, err := models.CountSessionByProductId(db, msg.ProductId)
	if err != nil {
		log.Println("Error counting session IDs: ", err)
		return nil, models.OutgoingMessage{Pa: "0", PV: "Server error counting sessions."}
	}
	switch msg.ProductId {
	case ProductIDCaptain:
		if NoOfCaptains == 0 {
			log.Println("WARNING INFO: Not Access of Captain App for this restaurant.")
			return nil, models.OutgoingMessage{Pa: "0", PV: "Not Access of Captain App for this restaurant"}
		} else if sessionCount >= NoOfCaptains {
			log.Println("WARNING INFO: Captain Login Limit Exceeded Contact Admin.")
			return nil, models.OutgoingMessage{Pa: "0", PV: "Captain Login Limit Exceeded Contact Admin"}
		}
	case ProductIDKitchen:
		if NoOfKds == 0 {
			log.Println("WARNING INFO: Not Access of Kitchen KDS App for this restaurant.")
			return nil, models.OutgoingMessage{Pa: "0", PV: "Not Access of Kitchen KDS for this restaurant"}
		} else if sessionCount >= NoOfKds {
			log.Println("WARNING INFO: Kitchen KDS Login Limit Exceeded Contact Admin.")
			return nil, models.OutgoingMessage{Pa: "0", PV: "Kitchen KDS Login Limit Exceeded Contact Admin"}
		}
	}

	connectionStatus, freshLogin, err := models.CheckCaptainConnectionStatus(db, msg.UserID, msg.IMEI)
	if err != nil {
		log.Println("Error checking captain connection status: ", err)
		return nil, models.OutgoingMessage{Pa: "0", PV: "Server error during connection check."}
	}

	var sessionID int64

	switch connectionStatus {
	case models.ConnectedFromDifferentIMEI:
		log.Printf("User %d already connected from a different device (IMEI: %s). Blocking new login from %s.", msg.UserID, msg.IMEI, msg.DeviceId)
		return nil, models.OutgoingMessage{
			Pa: "0",
			PV: "User already connected from another device. Please disconnect it first or contact admin.",
		}
	case models.ConnectedFromSameIMEI:
		err = db.QueryRow("SELECT session_id FROM captain_master WHERE user_id = ? AND imei = ?", msg.UserID, msg.IMEI).Scan(&sessionID)
		if err != nil {
			log.Printf("Error retrieving session_id for existing connection (user %d, imei %s): %v", msg.UserID, msg.IMEI, err)
			return nil, models.OutgoingMessage{Pa: "0", PV: "Server error retrieving existing session."}
		}
		_, updateErr := db.Exec("UPDATE captain_master SET last_sync = ?, device_info=? WHERE session_id = ?", lastSync, msg.DeviceId, sessionID)
		if updateErr != nil {
			log.Printf("Failed to update last_sync/device_info for existing session %d: %v", sessionID, updateErr)
			return nil, models.OutgoingMessage{Pa: "0", PV: "Server error updating existing session."}
		}
		log.Printf("User %d re-connected from same device (IMEI: %s). Session %d updated.", msg.UserID, msg.IMEI, sessionID)

	case models.NoExistingSession:
		result, insertErr := db.Exec("INSERT INTO captain_master (user_id, pid, last_login, last_sync, imei, device_info) VALUES (?, ?, ?, ?, ?, ?)",
			msg.UserID, msg.ProductId, lastSync, lastSync, msg.IMEI, msg.DeviceId)
		if insertErr != nil {
			log.Printf("Failed to insert new session for user %d: %v", msg.UserID, insertErr)
			return nil, models.OutgoingMessage{Pa: "0", PV: "Server error creating new session."}
		}
		sessionID, insertErr = result.LastInsertId()
		if insertErr != nil {
			log.Printf("Failed to retrieve last insert id for user %d: %v", msg.UserID, insertErr)
			return nil, models.OutgoingMessage{Pa: "0", PV: "Server error retrieving new session ID."}
		}
		log.Printf("User %d connected for the first time (IMEI: %s). New session Id %d created.", msg.UserID, msg.IMEI, sessionID)
	}

	outgoingMessage := models.OutgoingMessage{}
	if freshLogin == 1 { // Fresh Login, send full data
		kitchenCat := []string{}
		tables := []string{}
		sections := []string{}
		if msg.ProductId == ProductIDKitchen { // Use defined ProductID for clarity
			kitchenCat, err = models.FetchKitchenCategoryFromDB(db)
			if err != nil {
				log.Println("Error fetching Kitchen Category from database: ", err)
				return nil, models.OutgoingMessage{Pa: "0", PV: "Server error fetching kitchen categories."}
			}
			tables, err = models.GetTablesFromDB(db)
			if err != nil {
				log.Println("Error fetching tables from database: ", err)
				return nil, models.OutgoingMessage{Pa: "0", PV: "Server error fetching tables."}
			}
		} else { // Assume ProductIDCaptain or other types
			sections, err = models.FetchSectionsFromDB(db)
			if err != nil {
				log.Println("Error fetching sections from database: ", err)
				return nil, models.OutgoingMessage{Pa: "0", PV: "Server error fetching sections."}
			}
			tables, err = models.FetchTablesFromDB(db)
			if err != nil {
				log.Println("Error fetching tables from database: ", err)
				return nil, models.OutgoingMessage{Pa: "0", PV: "Server error fetching tables."}
			}
		}

		menu, err := models.FetchMenuFromDB(db)
		if err != nil {
			log.Println("Error fetching menu from database: ", err)
			return nil, models.OutgoingMessage{Pa: "0", PV: "Server error fetching menu."}
		}

		UPIQRCodeBase64String := ""
		if config.UPIQRCIMGPath == "" {
			log.Println("UPI QR Code image path is not configured.")
		} else {
			UPIQRCodePath := config.UPIQRCIMGPath
			UPIQRCodeBase64String, err = utils.ImageToBase64(UPIQRCodePath, true)
			if err != nil {
				log.Println("Error converting UPI QR code image to Base64: ", UPIQRCodePath, err)
			}
		}

		outgoingMessage = models.OutgoingMessage{
			Pa:     "1",
			Status: true,
			PV: map[string]interface{}{
				"fl":       freshLogin,
				"tables":   tables,
				"sections": sections,
				"kit_cat":  kitchenCat,
				"menu":     menu,
				"v":        VersionResponse,
				"as": map[string]interface{}{
					//"d_pt": 0,
					"ri":   config.RestoId,
					"rn":   config.RestoName,
					"isdt": config.IsDT,
					"tat":  config.TATMinutes,
					"sid":  sessionID,
					"uqr":  UPIQRCodeBase64String, // Add UPI QR code Base64 string
				},
			},
		}
	} else {
		outgoingMessage = models.OutgoingMessage{
			Pa: "1",
			PV: map[string]interface{}{
				"fl": freshLogin,
				"as": map[string]interface{}{
					//"d_pt": 0,
					"ri":   config.RestoId,
					"rn":   config.RestoName,
					"isdt": config.IsDT,
					"tat":  config.TATMinutes,
					"sid":  sessionID,
				},
			},
		}
	}

	// Update the fields of the 'client' object (passed by reference) for the defer and Manager.
	client.SessionID = sessionID
	client.UserID = msg.UserID
	client.ProductID = msg.ProductId

	return client, outgoingMessage
}

func handleAction2GetTables(db *sql.DB, msg *models.IncomingMessage, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	captain, ok := models.GetCaptainDetailsBySessionID(db, cap_SID)
	if !ok {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}
	userId := captain.UserId

	tableStatuses, err := models.FetchTablesByStatusFromDB(db, userId)
	if err != nil {
		log.Printf("Error fetching tables by status: %v", err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching table statuses."}
	}

	_, err = db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master: %v", err)
	}

	pvContent := map[string]interface{}{
		"r": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["r"])), ","), "[]"),
		"c": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["c"])), ","), "[]"),
		"p": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["p"])), ","), "[]"),
		"a": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["a"])), ","), "[]"),
		"t": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["t"])), ","), "[]"), //TAT Table List
		"u": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["u"])), ","), "[]"), //User Created Table List
	}
	return models.OutgoingMessage{
		Pa:     "2",
		Status: true,
		PV:     pvContent,
	}
}

func handleAction3AddKOT(db *sql.DB, msg *models.IncomingMessage, lastSync string, client *Client) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	_, err := db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master3: %v", err)
	}

	table, err := models.GetTableByID(db, msg.CV.TableId)
	if err != nil {
		log.Printf("Error fetching table %d: %v", msg.CV.TableId, err)
		return models.OutgoingMessage{Pa: "99", PV: "Server error fetching table details."}
	}

	if table.TabStatus == 4 {
		errorMsg := "Table " + table.TabLabel + " is currently reserved. Orders cannot be placed at this time."
		log.Println("Error : " + errorMsg)
		return models.OutgoingMessage{Pa: "99", PV: errorMsg}
	} else {
		var invId int
		var newInstance string
		if table.TabStatus == 1 {
			invId, newInstance = models.CreateInvoiceforCaptain(db, table, client.UserID)
			table.TabStatus = 2
			table.InvId = invId
		} else {
			invId = table.InvId
			newInstance, err = models.UpdateInvoiceLastInstance(db, invId)
			if err != nil {
				log.Println("Failed to update invoice with new kot instance: ", err)
				return models.OutgoingMessage{Pa: "99", PV: "Server error generating KOT instance."}
			}
		}

		kotArray := msg.CV.KOTCaptain
		var jsonKotItems []models.OrderItem
		var isFullKotNCV = true
		var fullKotNCV = 0
		for _, kot := range kotArray {
			var itemPrice = kot.ItemPrice
			var itemDiscAmt = 0.00
			var itemDiscPct = 0
			var itemDiscType = 0
			if kot.KotNCV > 0 {
				fullKotNCV = kot.KotNCV
				itemDiscAmt = (itemPrice * float64(kot.Qty))
				itemDiscPct = 100
				itemDiscType = 9
				//itemPrice = 0
			} else {
				isFullKotNCV = false
			}
			jsonKotItems = append(jsonKotItems, models.OrderItem{
				//KotId:      kot.ID,
				ItemId:       kot.ItemID,
				ItemName:     kot.ItemName,
				ItemPrice:    itemPrice,
				ItemQty:      kot.Qty,
				KotNcv:       kot.KotNCV,
				KitCat:       kot.KitchenCatID,
				SoftDelete:   kot.SoftDelete,
				SpInst:       kot.Notes,
				ItemDiscType: itemDiscType,
				ItemDiscPct:  float64(itemDiscPct),
				ItemDiscAmt:  itemDiscAmt,
			})
		}
		if !isFullKotNCV {
			fullKotNCV = 0
		}

		log.Printf("InvoiceId of running table: %d", invId)
		kotId, err := models.InsertTableKOT(db, jsonKotItems, invId, newInstance, fullKotNCV, client.UserID)
		if err != nil {
			log.Println("Failed to insert kot: ", err)
			return models.OutgoingMessage{Pa: "99", PV: "KOT not Submitted, Try Again!"}
		}

		custDetails := msg.CV.CD
		err = models.UpdateCustomerDetails(db, invId, custDetails.CustName, custDetails.CustMobile, custDetails.NoOfPerson, custDetails.CustGSTNo)
		if err != nil {
			log.Println("Failed to Update Customer Details: ", err)
			return models.OutgoingMessage{Pa: "99", PV: "Customer Details not Submitted, Try Again!"}
		}
		log.Println("Done Update Customer Details")

		models.CalculateInvoice(db, table.Id)

		print_pdf.PrintKOT(database.DB, kotId, false, true)

		return models.OutgoingMessage{
			Pa:     "3",
			Status: true,
		}
	}
}

func handleAction4GetTableOrder(db *sql.DB, msg *models.IncomingMessage, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	tableId := msg.CV.TableID
	_, err := db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master: %v", err)
	}

	table, err := models.GetTableByID(db, tableId)
	if err != nil {
		log.Printf("Error fetching table %d: %v", tableId, err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching table details."}
	}

	kotDetails, err := models.GetKotsByInvId(database.DB, table.InvId, false)
	if err != nil {
		log.Printf("Error GetKotsByInvId for invoice %d: %v", table.InvId, err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching KOT details."}
	}
	log.Printf("Records fetched from table_kot: %+v", kotDetails)

	orderDetails := models.ConvertKotDetailsToOrder(kotDetails, table)
	log.Printf("Converted orderDetails: %+v", orderDetails)

	custData, err := models.GetCustomerDetailsByInvoiceId(db, table.InvId)
	if err != nil {
		log.Printf("Error fetching customer details for table %d: %v", tableId, err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching customer details."}
	}
	custContent := map[string]string{
		"cn":  custData.CustName.String,
		"cm":  custData.CustMobile.String,
		"nop": fmt.Sprintf("%d", custData.NumberOfPeople),
		"cgn": custData.CustGstno.String,
		"ca":  "",
	}

	return models.OutgoingMessage{
		Pa:     "4",
		Status: true,
		PV: map[string]interface{}{
			"od": orderDetails,
			//"tb":            pvContent,
			"cd": custContent,
		},
	}
}

func handleAction5CloseOrder(db *sql.DB, msg *models.IncomingMessage, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	tableId := msg.CV.TableID
	_, err := db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master7: %v", err)
	}

	table, err := models.GetTableByID(db, tableId)
	if err != nil {
		log.Printf("Error fetching table %d: %v", tableId, err)
		return models.OutgoingMessage{Pa: "99", PV: "Server error fetching table details for close order."}
	}

	log.Printf("Id of table and Invoice ID selected is: %d, %d, Status: %d", table.Id, table.InvId, table.TabStatus)

	if table.TabStatus != 2 {
		log.Printf("Failed to close order: Table %d is not in running status (current status: %d)", tableId, table.TabStatus)
		if table.TabStatus == 1 {
			return models.OutgoingMessage{Pa: "98", PV: "Table " + table.TabLabel + " Invoice already generated."}
		} else {
			return models.OutgoingMessage{Pa: "99", PV: "Table " + table.TabLabel + " is not in running status. Please refresh table screen."}
		}
	} else {
		query := `UPDATE tables SET tab_status =? WHERE id =?`
		_, err := db.Exec(query, 3, tableId)
		if err != nil {
			log.Printf("Error updating table status to 3 for table %d: %v", tableId, err)
			return models.OutgoingMessage{Pa: "99", PV: "Server error updating table status."}
		}

		custDetails := msg.CV.CD
		err = models.UpdateCustomerDetails(db, table.InvId, custDetails.CustName, custDetails.CustMobile, custDetails.NoOfPerson, custDetails.CustGSTNo)
		if err != nil {
			log.Printf("Failed to Update Customer Details for invoice %d: %v", table.InvId, err)
			return models.OutgoingMessage{Pa: "99", PV: "Customer Details not Submitted, Try Again!"}
		}
		log.Println("Done Update Customer Details during close order.")

		return models.OutgoingMessage{
			Pa:     "5",
			Status: true,
			//PV:     pvContent,
		}
	}
}

func handleAction6EditKOT(db *sql.DB, msg *models.IncomingMessage, client *Client, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	_, err := db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master3: %v", err)
	}

	table, err := models.GetTableByID(db, msg.CV.TableId)
	if err != nil {
		log.Printf("Error fetching table %d: %v", msg.CV.TableId, err)
		return models.OutgoingMessage{Pa: "99", PV: "Server error fetching table details."}
	}

	if table.TabStatus == 2 {
		var invId = table.InvId

		kotArray := msg.CV.KOTCaptain
		kotId := msg.CV.KotId
		var kotItems []models.OrderItem
		for _, kot := range kotArray {
			var itemPrice = kot.ItemPrice
			if kot.KotNCV != 0 {
				itemPrice = 0
			}
			kotItems = append(kotItems, models.OrderItem{
				Id:         kot.ID,
				ItemId:     kot.ItemID,
				ItemName:   kot.ItemName,
				ItemPrice:  itemPrice,
				ItemQty:    kot.Qty,
				KotNcv:     kot.KotNCV,
				KitCat:     kot.KitchenCatID,
				SoftDelete: kot.SoftDelete,
				SpInst:     kot.Notes,
			})
		}

		err := controllers.EditKot(db, kotId, kotItems, client.UserID)
		if err != nil {
			return models.OutgoingMessage{Pa: "0", PV: err.Error()}
		}

		custDetails := msg.CV.CD
		err = models.UpdateCustomerDetails(db, invId, custDetails.CustName, custDetails.CustMobile, custDetails.NoOfPerson, custDetails.CustGSTNo)
		if err != nil {
			log.Println("Failed to Update Customer Details: ", err)
			return models.OutgoingMessage{Pa: "99", PV: "Customer Details not Submitted, Try Again!"}
		}
		log.Println("Done Update Customer Details")

		models.CalculateInvoice(db, table.Id)

		print_pdf.PrintKOT(database.DB, kotId, false, true)

		return models.OutgoingMessage{
			Pa:     "6",
			Status: true,
			/* PV: map[string]interface{}{
				"kotId": kotId,
				"tb":    pvContent,
			}, */
		}
	} else {
		// Handle other table statuses
		return models.OutgoingMessage{Pa: "0", PV: "Invalid table status"}
	}
}

func handleAction7GetTableInvoice(db *sql.DB, msg *models.IncomingMessage, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	tableId := msg.CV.TableID
	_, err := db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master: %v", err)
	}

	table, err := models.GetTableByID(db, tableId)
	if err != nil {
		log.Printf("Error fetching table %d: %v", tableId, err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching table details."}
	}

	if table.TabStatus != 5 {
		log.Printf("Error table status is not pending receipt for table. tableid : %d, table status : %d", tableId, table.TabStatus)
		return models.OutgoingMessage{Pa: "0", PV: "The bill for the table did not generate."}
	}

	invoiceDetails, err := models.GetInvoiceByID(db, table.InvId)
	if err != nil {
		log.Printf("Error fetching invoice %d: %v", table.InvId, err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching invoice details."}
	}

	invoiceJsonData, err := models.ConvertInvoiceDetailsToJSON(invoiceDetails)
	if err != nil {
		log.Printf("Error converting invoice %d to JSON: %v", table.InvId, err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error processing invoice details."}
	}

	kotDetails, err := models.GetKotsByInvId(database.DB, table.InvId, false)
	if err != nil {
		log.Printf("Error GetKotsByInvId for invoice %d: %v", table.InvId, err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching KOT details."}
	}
	log.Printf("Records fetched from table_kot: %+v", kotDetails)

	orderDetails := models.ConvertKotDetailsToOrder(kotDetails, table)
	log.Printf("Converted orderDetails: %+v", orderDetails)

	custData, err := models.GetCustomerDetailsByInvoiceId(db, table.InvId)
	if err != nil {
		log.Printf("Error fetching customer details for table %d: %v", tableId, err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching customer details."}
	}
	custContent := map[string]string{
		"cn":  custData.CustName.String,
		"cm":  custData.CustMobile.String,
		"nop": fmt.Sprintf("%d", custData.NumberOfPeople),
		"cgn": custData.CustGstno.String,
		"ca":  "",
	}

	return models.OutgoingMessage{
		Pa:     "7",
		Status: true,
		PV: map[string]interface{}{
			"od":  orderDetails,
			"inv": invoiceJsonData,
			"cd":  custContent,
		},
	}
}

func handleAction8Logout(db *sql.DB, msg *models.IncomingMessage) models.OutgoingMessage {
	// CheckSessionID is still good for an initial check, but the DB delete is now handled by defer.
	if !models.CheckSessionID(db, msg.CV.SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}
	log.Printf("User %d (Session %d) explicitly requested logout. DB cleanup deferred.", msg.UserID, msg.CV.SID)

	return models.OutgoingMessage{
		Pa:     "8",
		Status: true,
	}
}

func handleAction9GetCustomerDetails(db *sql.DB, msg *models.IncomingMessage, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	tableId := msg.CV.TableID
	_, err := db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master: %v", err)
	}

	table, err := models.GetTableByID(db, tableId)
	if err != nil {
		log.Printf("Error fetching table %d: %v", tableId, err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching table details."}
	}

	custData, err := models.GetCustomerDetailsByInvoiceId(db, table.InvId)
	if err != nil {
		log.Printf("Error fetching customer details for table %d: %v", tableId, err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching customer details."}
	}

	pvContent := map[string]string{
		"cn":  custData.CustName.String,
		"cm":  custData.CustMobile.String,
		"nop": fmt.Sprintf("%d", custData.NumberOfPeople),
		"cgn": custData.CustGstno.String,
		"ca":  "",
	}

	return models.OutgoingMessage{
		Pa: "9",
		PV: map[string]interface{}{
			"cd": pvContent,
		},
	}
}

func handleAction51GetKitchenPendingItems(db *sql.DB, msg *models.IncomingMessage, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	pvContent, err := models.GetKitchenPendingItems(db, msg.CV.LastLst)
	if err != nil {
		log.Printf("Error fetching Pending Items: %v", err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching pending kitchen items."}
	}
	log.Printf("Pending Items: %+v", pvContent)

	_, err = db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master: %v", err)
	}
	return models.OutgoingMessage{Pa: "51", Status: true, PV: pvContent}
}

func handleAction52GetKitchenDeliveredItems(db *sql.DB, msg *models.IncomingMessage, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	pvContent, err := models.GetKitchenDeliveredItems(db)
	if err != nil {
		log.Printf("Error fetching Delivered Items: %v", err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching delivered kitchen items."}
	}
	log.Printf("Delivered Items: %+v", pvContent)

	_, err = db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master: %v", err)
	}

	return models.OutgoingMessage{
		Pa:     "52",
		Status: true,
		PV: map[string]interface{}{
			"delivered_items": pvContent,
		},
	}
}

func handleAction53GetKitchenDeletedItems(db *sql.DB, msg *models.IncomingMessage, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	pvContent, err := models.GetKitchenDeletedItems(db)
	if err != nil {
		log.Printf("Error fetching Deleted Items: %v", err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching deleted kitchen items."}
	}
	log.Printf("Deleted Items: %+v", pvContent)

	_, err = db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master: %v", err)
	}

	return models.OutgoingMessage{
		Pa:     "53",
		Status: true,
		PV: map[string]interface{}{
			"deleted_items": pvContent,
		},
	}
}

func handleAction54GetActiveItemsKotWise(db *sql.DB, msg *models.IncomingMessage, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	pvContent, err := models.GetActiveItemsKotWise(db)
	if err != nil {
		log.Printf("Error fetching Active KOT Items: %v", err)
		return models.OutgoingMessage{Pa: "0", PV: "Server error fetching active KOT items."}
	}
	log.Printf("Active KOT Items: %+v", pvContent)

	_, err = db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master: %v", err)
	}

	return models.OutgoingMessage{
		Pa:     "54",
		Status: true,
		PV: map[string]interface{}{
			"active_kots": pvContent,
		},
	}
}

func handleAction55UpdateKitchenItemStatus(db *sql.DB, msg *models.IncomingMessage, lastSync string, sendFn SendEventFn) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	deliveryStatus := msg.CV.ISD
	kotItemIdsStr := msg.CV.KotItemIds
	kotItemIds := strings.Split(kotItemIdsStr, ",")

	status := true
	message := "Successfully Updated Delivery Status"

	if len(kotItemIds) == 0 {
		log.Println("No KOT Item IDs provided for update")
		status = false
		message = "No KOT Item IDs provided for update"
	}

	user, err := models.GetUserInfo(db)
	if err != nil {
		log.Println("Error fetching user info: ", err)
		status = false
		message = "Error fetching user info"
	}

	KotIntIDs := make([]int, len(kotItemIds))
	for i, idStr := range kotItemIds {
		id, atoiErr := strconv.Atoi(idStr)
		if atoiErr != nil {
			log.Printf("Invalid KOT Item ID format '%s': %v", idStr, atoiErr)
			status = false
			message = "KOT Item IDs contain invalid format."
			break
		}
		KotIntIDs[i] = id
	}

	if status {
		_, err = models.UpdateKitchenItemStatus(db, KotIntIDs, deliveryStatus, user.UserId)
		if err != nil {
			log.Println("Error updating kitchen item status: ", err)
			status = false
			message = "Error updating kitchen item status"
		}
	}

	_, err = db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Println("Failed to update last_sync in captain_master: ", err)
	}

	if status {
		NotifyCaptainsOfKitchenItemUpdate(db)
		sendFn("serverUpdate", map[string]string{
			"action": fmt.Sprintf("%d", msg.Action),
		})
	}

	return models.OutgoingMessage{
		Pa:     "55",
		Status: true,
		PV: map[string]interface{}{
			"status":  status,
			"message": message,
		},
	}
}

func handleAction56ReprintKitchenKOT(db *sql.DB, msg *models.IncomingMessage, lastSync string) models.OutgoingMessage {
	cap_SID := msg.CV.SID
	if !models.CheckSessionID(db, cap_SID) {
		return models.OutgoingMessage{Pa: "0", PV: "You are not active at POS, Login Again"}
	}

	kotId := msg.CV.KotId
	print_pdf.PrintKOT(database.DB, kotId, true, false)

	_, err := db.Exec("UPDATE captain_master SET last_sync = ? WHERE session_id = ?", lastSync, cap_SID)
	if err != nil {
		log.Printf("Failed to update last_sync in captain_master (reprint KOT): %v", err)
	}

	return models.OutgoingMessage{
		Pa:     "56",
		Status: true,
		PV: map[string]interface{}{
			"status":  true,
			"message": "Successfully printed KOT",
		},
	}
}

// --- Proactive Notification Functions (using ConnectionManager for targeted sends) ---

// NotifyCaptainsOfTableUpdate fetches the latest table statuses and sends them to all Captain apps.
func NotifyCaptainsOfTableUpdate(db *sql.DB) {
	//log.Println("Preparing to notify Captain apps of table status update...")

	/* tableStatuses, err := models.FetchTablesByStatusFromDB(db, 0) // 0 to fetch for all users
	if err != nil {
		log.Printf("Could not fetch table statuses for broadcast: %v", err)
		return
	}

	pvContent := map[string]interface{}{
		"r": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["r"])), ","), "[]"),
		"c": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["c"])), ","), "[]"),
		"p": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["p"])), ","), "[]"),
		"a": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["a"])), ","), "[]"),
		"t": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["t"])), ","), "[]"), //TAT Table List
		"u": strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tableStatuses["u"])), ","), "[]"), //User Created Table List
	} */

	notificationMessage := models.OutgoingMessage{
		Pa:     "100", // Action 2 is used for table status updates by Captain apps
		Status: true,
		//PV:     pvContent,
	}

	// Use SendToProduct to target only Captain apps (ProductIDCaptain)
	Manager.SendToProduct(ProductIDCaptain, notificationMessage)
	log.Println("Broadcasted table status update to all Captain apps.", notificationMessage)
}

// NotifyCaptainsOfKitchenItemUpdate fetches the latest kitchen item statuses (e.g., pending, delivered)
// and sends them to all Kitchen apps.
func NotifyCaptainsOfKitchenItemUpdate(db *sql.DB) {
	//log.Println("Preparing to notify Kitchen apps of kitchen item status update...")

	notificationMessage := models.OutgoingMessage{
		Pa:     "57", // Re-using Action 57 for broadcasting pending item updates to Kitchen apps
		Status: true,
		PV: map[string]interface{}{
			"status":  true,
			"message": "Kot Updated. please Refresh",
		},
	}
	// Use SendToProduct to target only Kitchen apps (ProductIDKitchen)
	Manager.SendToProduct(ProductIDKitchen, notificationMessage)
	log.Println("Broadcasted kitchen pending items update to all Kitchen apps. ", notificationMessage)
}

func NotifyCaptainsOfLogoutUpdate(db *sql.DB) {
	//log.Println("Preparing to notify Captain apps of logout update...")

	notificationMessage := models.OutgoingMessage{
		Pa:     "8", // Action 8 is used for logout updates by Captain apps
		Status: true,
		PV: map[string]interface{}{
			"status":  true,
			"message": "POS Edge logged out successfully",
		},
	}

	// Use SendToProduct to target only Captain apps (ProductIDCaptain)
	Manager.SendToProduct(ProductIDCaptain, notificationMessage)
	log.Println("Broadcasted logout update to all Captain apps. ", notificationMessage)
}

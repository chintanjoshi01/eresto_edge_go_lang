package services

import (
	"log"
	"strconv"
)

// NotificationService handles notifications
type NotificationService struct{}

// NewNotificationService creates a new notification service
func NewNotificationService() *NotificationService {
	return &NotificationService{}
}

// EmitEvent emits a notification event
func (ns *NotificationService) EmitEvent(eventName string, message string) {
	log.Printf("Event '%s' emitted with message: %s\n", eventName, message)
}
func (ns *NotificationService) Notify(message string) {
	// This is a placeholder for actual notification logic
	// For example, you could use a channel to send notifications to subscribers
	log.Println("Notification:", message)
}
func (ns *NotificationService) NotifyNewOrder(orderID int) {
	// Notify about a new order
	message := "New order placed successfully with ID: " + strconv.Itoa(orderID)
	ns.Notify(message)
	ns.EmitEvent("new_order", message)
	log.Println("Notification for new order:", message)
}

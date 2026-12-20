package hubs

import (
	"fmt"

	"myapp/internal/app/contracts"

	socket "github.com/nicklasjeppesen/going_internal/super/socket"
)

// SampleHub answers the websocket at /ws/example (see routes/socket.go and
// assets/js/socket.js).
type SampleHub struct {
	socket.BaseHub
	logger contracts.Logger
}

// Loader resolves SampleHub's dependencies from the container. Since it
// returns nothing, socket.Router keeps using this same *SampleHub instance —
// Loader just fills in its fields.
func (hub *SampleHub) Loader(logger contracts.Logger) {
	hub.logger = logger
}

// RegisterRoutes maps the events a client can send to their handlers.
func (hub *SampleHub) RegisterRoutes() {
	hub.On("new_message", hub.handleNewMessage)
}

func (hub *SampleHub) handleNewMessage(parameters []string, client *socket.Client) error {
	hub.logger.Log("Received new message: " + fmt.Sprintf("%v", parameters))

	client.SendMessage("new_message", "Thank you for your message")
	return nil
}

// CancelConnection runs when a client closes the connection.
func (hub *SampleHub) CancelConnection(client *socket.Client) {
	hub.logger.Log("A client closed the connection")
}

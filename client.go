package main

import (
	"github.com/gorilla/websocket"
)

type Client struct {
	id string

	nexus *Nexus

	room *Chatroom

	conn *websocket.Conn

	send chan Message

	state clientState

	// used to restore conversation from specific point in the past rather than always jump to present
	lastConsumedMessage string
}

type clientState int

const (
	ClientActive clientState = iota
	ClientInactive
	ClientUnregistered
	ClientRemoved
)

/** Read socket, wrap content into stateful instance and forward it to the room chat.
 */
func (client *Client) readSocket() {

}

/** Receive data from room chat and forward it to the socket.
 */
func (client *Client) writeToSocket() {

}

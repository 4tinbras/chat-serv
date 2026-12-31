package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

type SocketHandler interface {
	readSocket()
	writeToSocket()
}

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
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
	defer client.cleanupReading()

	for {
		fmt.Println("Client is reading message from socket")

		_, message, err := client.conn.ReadMessage()
		if err != nil {
			fmt.Printf("Error intercepted %s\n", err)

			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		var wrappedMessage = newMessage(string(message), client.id)

		fmt.Printf("Client sends to chatroom: %s message %s\n", client.room.name, message)

		client.room.broadcast <- *wrappedMessage
	}
}

/** Receive data from room chat and forward it to the socket.
 */
func (client *Client) writeToSocket() {
	ticker := time.NewTicker(pingPeriod)
	defer client.cleanupWriting(ticker)

	for {
		select {
		case message, ok := <-client.send:
			client.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Nexus closed the channel. Usually indicates exception that was unhandled.
				fmt.Println("Nexus closed the connection")

				client.conn.WriteMessage(websocket.CloseMessage, ([]byte)("Nexus or chatroom closed the channel"))
				return
			}

			w, err := client.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}

			fmt.Printf("Client is about to marshall message: %s\n", message.Content)

			marshalledMessage1, err2 := json.Marshal(message)
			if err2 != nil {
				return
			}
			w.Write(marshalledMessage1)
			// w.Write(newline)

			fmt.Printf("Message has been commited to the socket\n")

			// Add queued chat messages to the current websocket message.
			n := len(client.send)
			for i := 0; i < n; i++ {
				marshalledMessage2, err2 := json.Marshal(<-client.send)
				if err2 != nil {
					return
				}

				fmt.Printf("Queueing message: %s\n", marshalledMessage2)

				w.Write(newline)
				w.Write(marshalledMessage2)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:

			fmt.Println("Ticker channel triggered")
			client.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (client *Client) cleanupReading() {
	client.nexus.unregister <- client
	client.conn.Close()
}

func (client *Client) cleanupWriting(ticker *time.Ticker) {
	ticker.Stop()
	client.conn.Close()
}

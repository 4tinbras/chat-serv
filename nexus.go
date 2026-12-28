package main

import (
	"fmt"

	"github.com/google/uuid"
)

type contexted interface {
	start()
}

/** Nexus is an instance grouping chatrooms and a gateway to accessing them.
 */
type Nexus struct {
	clients    map[string]*Client
	chatrooms  map[string]*Chatroom
	register   chan *Client
	unregister chan *Client
}

func newNexus() *Nexus {
	this := &Nexus{
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[string]*Client),
		chatrooms:  make(map[string]*Chatroom),
	}

	lobbyRoom := newChatroom(uuid.New().String(), "lobby")
	this.chatrooms["lobby"] = lobbyRoom
	return this
}

/** Starts wrapper for all chatrooms - creates default room and handles clients connecting for the first time by adding them to default chat room
 */
func (nexus *Nexus) start() {
	for {
		select {
		case client := <-nexus.register:
			fmt.Printf("Opening channel for %s\n", client.id)
			client.state = ClientActive
			nexus.clients[client.id] = client
			nexus.chatrooms["lobby"].clients[client.id] = client
			client.room = nexus.chatrooms["lobby"]

		case client := <-nexus.unregister:
			if _, ok := nexus.clients[client.id]; ok && ClientActive == nexus.clients[client.id].state {
				fmt.Printf("Closing channel %s\n", client.id)
				nexus.clients[client.id].state = ClientUnregistered
				close(client.send)
			}
		}

	}
}

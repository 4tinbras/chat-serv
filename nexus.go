package main

import (
	"github.com/google/uuid"
)

/** Nexus is an instance grouping chatrooms and a gateway to accessing them.
 */
type Nexus struct {
	clients    map[string]*Client
	chatrooms  []Chatroom
	register   chan *Client
	unregister chan *Client
}

func newNexus() *Nexus {
	return &Nexus{
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[string]*Client),
		chatrooms:  []Chatroom{*newChatroom(uuid.New().String(), "lobby")},
	}
}

/** Starts wrapper for all chatrooms - creates default room and handles clients connecting for the first time by adding them to default chat room
 */
func (nexus *Nexus) start() {

}

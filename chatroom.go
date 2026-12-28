package main

import "fmt"

type Chatroom struct {
	id        string
	name      string
	clients   map[string]*Client
	enter     chan *Client
	leave     chan *Client
	broadcast chan Message
}

func newChatroom(id string, name string) *Chatroom {
	return &Chatroom{
		id:        id,
		name:      name,
		enter:     make(chan *Client),
		leave:     make(chan *Client),
		clients:   make(map[string]*Client),
		broadcast: make(chan Message, 5),
	}
}

/**Starts listening for joiners and leavers of the rooms, backups content in a file
 */
func (chatroom *Chatroom) start() {
	for {
		select {
		case client := <-chatroom.enter:
			fmt.Printf("Client enters the room %s\n", client.id)
			chatroom.clients[client.id] = client
			client.room = chatroom
		case client := <-chatroom.leave:
			if _, ok := chatroom.clients[client.id]; ok && ClientActive == chatroom.clients[client.id].state {
				fmt.Printf("Client leaves the room %s\n", client.id)
				delete(chatroom.clients, client.id)
			}
		}
	}
}

package main

import (
	"fmt"
	"time"
)

type Starter interface {
	start()
}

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
			fmt.Printf("Client %s enters the room %s\n", client.id, chatroom.name)
			chatroom.clients[client.id] = client
			client.room = chatroom
		case client := <-chatroom.leave:
			if _, ok := chatroom.clients[client.id]; ok && ClientActive == chatroom.clients[client.id].state {
				fmt.Printf("Client %s leaves the room %s\n", client.id, chatroom.name)
				delete(chatroom.clients, client.id)
			}
		case message := <-chatroom.broadcast:
			fmt.Printf("Message %s received in room %s\n", message.Id, chatroom.name)

			message.State = messageAcknowledged
			message.Timestamp = time.Now().Unix()

			for clientId := range chatroom.clients {
				if ClientActive == chatroom.clients[clientId].state {
					select {
					case chatroom.clients[clientId].send <- message:
					// if message was malformed - close the connection;
					// could be handled in a less heavy-handed way too
					default:
						close(chatroom.clients[clientId].send)
						delete(chatroom.clients, clientId)
					}
				}
			}
		}
	}
}

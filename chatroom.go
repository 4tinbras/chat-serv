package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

type Starter interface {
	start()
}

type Chatroom struct {
	id         string
	name       string
	clients    map[string]*Client
	enter      chan *Client
	leave      chan *Client
	broadcast  chan Message
	backupPath string
	stop       chan string
}

func newChatroom(id string, name string) *Chatroom {
	return &Chatroom{
		id:         id,
		name:       name,
		enter:      make(chan *Client),
		leave:      make(chan *Client),
		clients:    make(map[string]*Client),
		broadcast:  make(chan Message, 5),
		backupPath: os.TempDir() + "/" + name,
		stop:       make(chan string),
	}
}

/**Starts listening for joiners and leavers of the rooms, backups content in a file
 */
func (chatroom *Chatroom) start() {
	f, err := os.OpenFile(chatroom.backupPath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)

	check(err)
	defer f.Close()

forloop:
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

			marshalled, err := json.Marshal(message)
			check(err)

			if _, err = f.Write(marshalled); err != nil {
				panic(err)
			}
			if _, err = f.Write(newline); err != nil {
				panic(err)
			}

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
		case stop := <-chatroom.stop:
			fmt.Printf("Stopping the loop due to %s\n", stop)
			break forloop
		}
	}
}

func (chatroom *Chatroom) readBackupFile() []Message {
	file, err := os.Open(chatroom.backupPath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	backedupMessages := make([]Message, 0)
	var currentLine string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		currentLine = scanner.Text()
		fmt.Println(currentLine)

		var currentMessage Message
		json.Unmarshal(([]byte)(currentLine), &currentMessage)
		backedupMessages = append(backedupMessages, currentMessage)
	}

	return backedupMessages
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

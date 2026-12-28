package main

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

}

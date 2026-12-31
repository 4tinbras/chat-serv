package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// TODO: nexus should be mocked
// TODO: socket shutdowns after message is consumed
func TestReadSocket(t *testing.T) {
	clientId := "clientId"

	var clientInstance *Client

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)

		if err != nil {
			return
		}

		nexus := newNexus()

		clientInstance = &Client{id: clientId, nexus: nexus, room: nexus.chatrooms["lobby"], conn: conn, send: make(chan Message, 5)}

		go clientInstance.readSocket()
	}))

	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/connws"
	client, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("could not connect to WebSocket server: %v", err)
	}
	defer client.Close()

	time.Sleep(100 * time.Millisecond)

	fmt.Println("Sending message")
	socketMessage := "Test message"

	w, err := client.NextWriter(websocket.TextMessage)
	w.Write(([]byte)(socketMessage))
	w.Close()

	broadcastedMsg := <-clientInstance.nexus.chatrooms["lobby"].broadcast

	if err != nil {
		t.Fatalf("could not read message from WebSocket server: %v", err)
	}

	if socketMessage != broadcastedMsg.Content {
		t.Errorf("expected response '%s', but got '%s'", broadcastedMsg.Content, socketMessage)
	}
}

// TODO: nexus should be mocked
func TestWriteToSocket(t *testing.T) {
	clientId := "clientId"

	var clientInstance *Client

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		clientInstance = &Client{id: clientId, nexus: newNexus(), conn: conn, send: make(chan Message, 5)}

		go clientInstance.writeToSocket()
	}))

	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/connws"
	client, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("could not connect to WebSocket server: %v", err)
	}
	defer client.Close()

	messageToSocket := newMessage("Test message", clientId)

	clientInstance.send <- *messageToSocket

	time.Sleep(100 * time.Millisecond)

	_, response, err := client.ReadMessage()
	marshalledMessage, err := json.Marshal(messageToSocket)
	if err != nil {
		t.Fatalf("could not read message from WebSocket server: %v", err)
	}

	if string(response) != string(marshalledMessage) {
		t.Errorf("expected response '%s', but got '%s'", string(marshalledMessage), string(response))
	}

}

func MockSocketHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Entered mock socket handler")
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()
}

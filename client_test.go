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

// ideally that would be decoupled from running actual nexus instance
func TestWriteToSocket(t *testing.T) {
	nexus := newNexus()
	go nexus.start()

	clientId := "clientId"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		registerClient(nexus, clientId, w, r)
	}))
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/connws"
	client, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("could not connect to WebSocket server: %v", err)
	}
	defer client.Close()

	messageToSocket := newMessage("Test message", clientId)

	nexus.clients[clientId].send <- *messageToSocket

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

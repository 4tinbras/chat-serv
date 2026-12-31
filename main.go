package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var addr = flag.String("addr", ":8080", "http service address")

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

const (
	writeWait = 10 * time.Second

	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	maxMessageSize = 512
)

func main() {

	fmt.Println("Starting the server")

	flag.Parse()
	nexus := newNexus()

	go nexus.start()

	http.HandleFunc("/connws/{id}", func(w http.ResponseWriter, r *http.Request) {
		var clientId string
		if r.PathValue("id") != "" {
			clientId = r.PathValue("id")
		} else {
			clientId = uuid.New().String()
		}

		registerClient(nexus, clientId, w, r)
	})

	log.Printf("Starting server on: %s", *addr)

	err := http.ListenAndServe(*addr, nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}

func registerClient(nexus *Nexus, clientId string, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	conn.SetReadLimit(maxMessageSize)
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error { conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })

	if err != nil {
		log.Println(err)
		return
	}

	client := &Client{id: clientId, nexus: nexus, conn: conn, send: make(chan Message, 5)}
	client.nexus.register <- client

	go client.writeToSocket()
	go client.readSocket()
}

package main

import (
	"testing"
)

func TestRegisteringNewClient(t *testing.T) {

	nexus := newNexus()

	go nexus.start()

	clientId := "testClient"
	// client := &Client{id: clientId, nexus: nexus, conn: conn, send: make(chan Message, 5)}
	client := &Client{id: clientId, nexus: nexus, send: make(chan Message, 5)}
	nexus.register <- client

	want := client
	got := nexus.clients[clientId]

	if 1 != len(nexus.clients) {
		t.Error("client list was different than expected")
	}

	if want != got {
		t.Errorf("Registered client was meant to be %s but is %s", got.id, want.id)
	}

	if ClientActive != got.state {
		t.Error("Client state was not set to active")
	}
}

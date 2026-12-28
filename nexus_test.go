package main

import (
	"testing"
	"time"
)

func TestRegisteringAndUnregisteringNewClient(t *testing.T) {

	nexus := newNexus()

	go nexus.start()

	clientId := "testClient"
	// client := &Client{id: clientId, nexus: nexus, conn: conn, send: make(chan Message, 5)}
	// should be rewritten as a mock as a whole object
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

	// if nexus.chatrooms["lobby"] != got.room {
	// 	t.Errorf("Client was meant to be in room %s but is %s", nexus.chatrooms["lobby"].id, want.room.id)
	// }

	if ClientActive != got.state {
		t.Error("Client state was not set to active")
	}

	nexus.unregister <- client

	// flow carries on and unregistering happens after test assertion is checked unless additional wait is added
	time.Sleep(100 * time.Millisecond)

	if 1 != len(nexus.clients) {
		t.Error("client list was different than expected")
	}

	if ClientUnregistered != got.state {
		t.Error("Client state was not set to unregistered")
	}
}

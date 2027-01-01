package main

import (
	"testing"
	"time"
)

func TestEntersAndLeaves(t *testing.T) {
	subject := newChatroom("testId", "lobby")

	go subject.start()

	clientId := "testClient"
	client := &Client{id: clientId, state: ClientActive, send: make(chan Message, 5)}

	subject.enter <- client

	want := client
	got := subject.clients[clientId]

	if 1 != len(subject.clients) {
		t.Error("client list was different than expected")
	}

	if want != got || got.room != subject {
		t.Errorf("Registered client was meant to be %s but is %s", got.id, want.id)
	}

	subject.leave <- client

	// flow carries on and unregistering happens after test assertion is checked unless additional wait is added
	time.Sleep(100 * time.Millisecond)

	if 0 != len(subject.clients) {
		t.Error("client list was different than expected")
	}
}

func TestHandlingValidMessage(t *testing.T) {

	subject := newChatroom("testId", "lobby")
	backupFilePath := t.TempDir() + "/" + subject.name
	subject.backupPath = backupFilePath

	go subject.start()

	clientId := "testClient"
	client := &Client{id: clientId, state: ClientActive, send: make(chan Message, 5)}

	subject.enter <- client

	subject.broadcast <- *newMessage("test message", clientId)

	got := <-subject.clients[clientId].send // <- refactor to mock client and verify that method was called

	if got.Content != "test message" || got.Author != clientId {
		t.Error("Received invalid message")
	}

	subject.broadcast <- *newMessage("test message", clientId)

	truaVal := "Test needs"
	subject.stop <- truaVal

	messages := subject.readBackupFile()

	if 2 != len(messages) {
		t.Error("Backup should have different message count")
	}

}

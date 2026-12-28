package main

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	Id        string       `json:"id"`
	Content   string       `json:"content"`
	Timestamp int64        `json:"timestamp"`
	Author    string       `json:"author"`
	State     messageState `json:"state"`
}

func newMessage(content string, author string) *Message {
	mess := new(Message)
	mess.Id = uuid.New().String()
	mess.Timestamp = time.Now().Unix()
	mess.State = 0

	mess.Content = content
	mess.Author = author

	return mess
}

type messageState int

const (
	messagePending messageState = iota
	messageAcknowledged
	messageFailed
)

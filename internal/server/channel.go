package server

import "uuid"

type Channel struct {
	name    string
	topic   string
	clients map[uuid.UUID]*User
}

func NewChannel(name string) *Channel {
	return &Channel{clients: map[uuid.UUID]*User{}, topic: "New channel!"}
}

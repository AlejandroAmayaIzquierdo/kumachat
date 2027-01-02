package server

import "uuid"

type Channel struct {
	name       string
	topic      string
	topicSetBy string
	topicSetAt int64
	clients    map[uuid.UUID]*User
}

func NewChannel(name string) *Channel {
	return &Channel{clients: map[uuid.UUID]*User{}, topic: "New channel!"}
}

func (channel *Channel) ChannelEmpty() bool {

	if len(channel.clients) == 0 {
		return true
	}

	for _, client := range channel.clients {
		if client != nil {
			return true
		}
	}

	return false
}

package server

import (
	"strings"
)

type Command struct {
	handler func(server *Server, user *User, msg string)
	command string
}

func ResolveCommand(msg string) (Command, error) {
	parts := strings.Split(msg, " ")
	command_key := parts[0]

	command, exist := COMMANDS[command_key]

	if !exist {
		return Command{}, ErrCommandNotFound
	}

	return command, nil
}

var ALLOW_UNREGISTERED_COMMANDS []string = []string{"CAP", "NICK", "USER", "JOIN", "AUTHENTICATE"}

var COMMANDS map[string]Command = map[string]Command{
	//Connection Messages
	"CAP": {
		handler: capHandler,
		command: "CAP",
	},
	"AUTHENTICATE": {
		handler: authenticateHandler,
		command: "AUTHENTICATE",
	},
	"PASS": {
		handler: passHandler,
		command: "PASS",
	},
	"NICK": {
		handler: nickHandler,
		command: "NICK",
	},
	"USER": {
		handler: userHandler,
		command: "USER",
	},
	"PING": {
		handler: pingHandler,
		command: "PING",
	},
	"OPER": {
		handler: operHandler,
		command: "OPER",
	},
	"QUIT": {
		handler: quitHandler,
		command: "QUIT",
	},
	// Channel Operations
	"JOIN": {
		handler: joinHandler,
		command: "JOIN",
	},
	"PART": {
		handler: partHandler,
		command: "PART",
	},
	"TOPIC": {
		handler: topicHandler,
		command: "PART",
	},
	"NAMES": {
		handler: namesHandler,
		command: "NAMES",
	},
	"LIST": {
		handler: listHandler,
		command: "LIST",
	},
	// Sending Messages
	"PRIVMSG": {
		handler: privmsgHandler,
		command: "PRIVMSG",
	},
}

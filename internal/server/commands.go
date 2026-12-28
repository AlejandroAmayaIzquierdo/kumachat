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
	"CAP": {
		handler: capHandler,
		command: "CAP",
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
	"JOIN": {
		handler: joinHandler,
		command: "JOIN",
	},
	"PRIVMSG": {
		handler: privmsgHandler,
		command: "PRIVMSG",
	},
	"AUTHENTICATE": {
		handler: authenticateHandler,
		command: "AUTHENTICATE",
	},
	"NAMES": {
		handler: namesHandler,
		command: "NAMES",
	},
	"QUIT": {
		handler: quitHandler,
		command: "QUIT",
	},
	"LIST": {
		handler: listHandler,
		command: "LIST",
	},
}

package main

import (
	"errors"
	"log"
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

var ALLOW_UNREGISTERED_COMMANDS []string = []string{"CAP", "NICK", "USER", "JOIN"}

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
}

func capHandler(server *Server, user *User, msg string) {
	parts := strings.Split(msg, " ")
	subcommand := parts[1]
	switch subcommand {
	case "LS":
		server.SendMessage(":"+server.name+" CAP * LS :", user)
	case "REQ":
		server.SendMessage(":"+server.name+" CAP * NAK :unsupported capabilities", user)
	case "END":
		log.Println("CAP negotiation completed")
	default:
		server.SendMessage(":"+server.name+" 410 * "+subcommand+" :Invalid CAP command", user)
	}
}
func nickHandler(server *Server, user *User, msg string) {
	parts := strings.Split(msg, " ")
	nick := parts[1]
	log.Printf("Nick Updated to %s", nick)
	user.Nick = nick
}
func userHandler(server *Server, user *User, msg string) {
	if user.Registered {
		// TODO return error
		return
	}

	parts := strings.Split(msg, " ")

	realName := strings.Split(msg, ":")[len(strings.Split(msg, ":"))-1]
	userName := parts[1]

	if len(userName) <= 1 {
		// TODO return error
		return
	}

	user.UserName = userName
	user.RealName = realName
}
func pingHandler(server *Server, user *User, msg string) {
	parts := strings.Split(msg, " ")
	if len(parts) > 1 {
		server.SendMessage("PONG "+parts[1], user)
	}
}
func joinHandler(server *Server, user *User, msg string) {

	if !user.Registered {
		return
	}

	parts := strings.Split(msg, " ")
	user.channel = parts[1]

	log.Printf("User: %s change channel to %s\n", user.Nick, user.channel)
}
func privmsgHandler(server *Server, user *User, msg string) {
	parts := strings.Split(msg, " ")
	channel := parts[1]
	source_msg := strings.Split(msg, ":")[len(strings.Split(msg, ":"))-1]
	server.BroadCastChannel(":"+user.Nick+" PRIVMSG "+channel+" :"+source_msg, channel, user)
}

type ErrorCommand int

const (
	ERR_ALREADYREGISTERED ErrorCommand = 462
)

var ErrCommandNotFound = errors.New("Command Not Found")

func ResolveErrorCommand(code ErrorCommand, client_name string) (string, error) {
	var toReturn string
	switch code {
	case ERR_ALREADYREGISTERED:
		toReturn = ""
	}

	if toReturn == "" {
		return "", ErrCommandNotFound
	}

	return toReturn, nil
}

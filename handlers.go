package main

import (
	"log"
	"strings"
)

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
		server.SendMessage(ResolveErrorCommand(ERR_ALREADYREGISTERED, server.name, "USER", user.channel), user)
		return
	}

	parts := strings.Split(msg, " ")

	realName := strings.Split(msg, ":")[len(strings.Split(msg, ":"))-1]
	userName := parts[1]

	if len(userName) <= 1 {
		server.SendMessage(ResolveErrorCommand(ERR_NEEDMOREPARAMS, server.name, "USER", user.channel), user)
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
	target := parts[1]
	text := strings.Split(msg, ":")[len(strings.Split(msg, ":"))-1]

	targetType := target[0] // Primer caracter del canal

	switch targetType {
	case '#': //Chanel
		server.BroadCastChannel(":"+user.Nick+" PRIVMSG "+target+" :"+text, target, user)
	case '$': // whole server
		server.BroadCastMessage(":"+user.Nick+" PRIVMSG "+target+" :"+text, user)
	default: // If a channel or server should be a user a private msg
		target_user := server.userManager.GetByNickName(target)

		if target_user == nil {
			server.SendMessage(ResolveErrorCommand(ERR_NORECIPIENT, server.name, "PRIVMSG", target), user)
			return
		}

		server.SendMessage(":"+user.Nick+" PRIVMSG "+target+" :"+text, target_user)
	}

}

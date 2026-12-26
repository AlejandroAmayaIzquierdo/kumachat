package server

import (
	"encoding/base64"
	"kumachat/internal/store"
	"log"
	"strings"
)

func capHandler(server *Server, user *User, msg string) {
	parts := strings.Split(msg, " ")
	subcommand := parts[1]
	switch subcommand {
	case "LS":
		server.SendMessage(":"+server.name+" CAP * LS :sasl=PLAIN", user)
	case "REQ":
		extensions := strings.Split(msg, ":")[len(strings.Split(msg, ":"))-1]
		//TODO Si una extension no esta disponible habria que lanzar NACK
		server.SendMessage(":"+server.name+" CAP * ACK :"+extensions, user)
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

func authenticateHandler(server *Server, user *User, msg string) {
	if user.Authenticated {
		return
	}

	if !user.Authenticating {
		user.Authenticating = true
		server.SendMessage("AUTHENTICATE +", user)
		return
	}

	pass_buf := strings.Split(msg, " ")[1]
	user.buffAuth += pass_buf

	if pass_buf == "*" { // Auth aborted
		server.SendMessage(":"+server.name+" 906 :SASL authentication aborted", user)
		return
	}

	if len([]byte(pass_buf)) < 400 || pass_buf == "+" { // Signal end of response
		data, err := base64.StdEncoding.DecodeString(user.buffAuth)

		if err != nil {
			server.SendMessage(":"+server.name+" 904 :SASL authentication failed", user)
			return
		}

		authData, err := SplitPlainAuthMsg(data)

		if err != nil {
			server.SendMessage(":"+server.name+" 904 :SASL authentication failed", user)
			return
		}

		var authorization = authData[0]
		var pass = authData[2]

		log.Printf("Auth data %s %s", authorization, pass)

		if authorization == "" || pass == "" {
			server.SendMessage(":"+server.name+" 904 :SASL authentication failed", user)
			return
		}

		ok, err := store.VerifyPass(server.db, authorization, pass)

		if !ok {
			server.SendMessage(":"+server.name+" 904 :SASL authentication failed", user)
			return
		}

		server.SendMessage(":"+server.name+" 903 :SASL authentication successful", user)
		user.Authenticated = true
		user.Authenticating = false
		user.buffAuth = ""
	}

}

func SplitPlainAuthMsg(msg []byte) ([3]string, error) {
	var auth [3]string

	index := 0
	for _, r := range msg {
		if r == 0 {
			index++
			continue
		}

		if index > 2 {
			return auth, ErrAuthFormatMsg
		}
		auth[index] += string(r)
	}

	return auth, nil
}

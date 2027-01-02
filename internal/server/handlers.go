package server

import (
	"encoding/base64"
	"errors"
	"fmt"
	"kumachat/internal/store"
	"log"
	"strings"
	"time"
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
		if user.Authenticated && user.Authenticating {
			user.Authenticating = false
		}
		log.Println("CAP negotiation completed")
	default:
		server.SendMessage(":"+server.name+" 410 * "+subcommand+" :Invalid CAP command", user)
	}
}

func nickHandler(server *Server, user *User, msg string) {
	parts := strings.Split(msg, " ")
	nick := parts[1]

	if nick == "" {
		// TODO return err
		return
	}
	log.Printf("Nick Updated to %s", nick)
	user.Nick = nick
}

func userHandler(server *Server, user *User, msg string) {
	if user.Registered {
		server.SendMessage(ResolveErrorCommand(ERR_ALREADYREGISTERED, server.name, "USER", ""), user)
		return
	}

	parts := strings.Split(msg, " ")

	realName := strings.Split(msg, ":")[len(strings.Split(msg, ":"))-1]
	userName := parts[1]

	if len(userName) <= 1 {
		server.SendMessage(ResolveErrorCommand(ERR_NEEDMOREPARAMS, server.name, "USER", ""), user)
		return
	}

	user.UserName = userName
	user.RealName = realName
}

func pingHandler(server *Server, user *User, msg string) {
	parts := strings.Split(msg, " ")
	if len(parts) > 1 {
		token := parts[1]
		server.SendMessage(
			fmt.Sprintf(":%s PONG %s %s", server.name, server.name, token),
			user)
	}
}

func joinHandler(server *Server, user *User, msg string) {

	if !user.Registered {
		return
	}

	parts := strings.Split(msg, " ")
	params := parts[1]

	for channel := range strings.SplitSeq(params, ",") {
		server.userManager.JoinChannel(channel, user)

		log.Printf("User: %s change channel to %s\n", user.Nick, channel)
		server.BroadCastChannel(fmt.Sprintf(":%s!%s@%s JOIN %s", user.Nick, user.UserName, server.name, channel), channel)
	}
}

func privmsgHandler(server *Server, user *User, msg string) {
	parts := strings.Split(msg, " ")
	target := parts[1]
	text := strings.Split(msg, ":")[len(strings.Split(msg, ":"))-1]

	targetType := target[0] // Primer caracter del canal

	switch targetType {
	case '#': //Chanel
		server.BroadCastChannelWithOrigin(":"+user.Nick+" PRIVMSG "+target+" :"+text, target, user)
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

	if len([]byte(pass_buf)) < 400 { // Signal end of response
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
		server.SendMessage(
			fmt.Sprintf(":%s 900 %s %s!%s@%s %s :You are now logged in as %s",
				server.name, user.Nick, user.Nick, user.UserName, server.name, authorization, authorization),
			user)

		server.SendMessage(fmt.Sprintf(":%s 903 %s :SASL authentication successful", server.name, user.Nick), user)
		user.Authenticated = true
		user.Authorization = authorization
		user.buffAuth = ""

	}

}

func namesHandler(server *Server, user *User, msg string) {

	parts := strings.Split(msg, " ")
	target := parts[1]

	// If channel doesn´t exist return err msg
	users := server.userManager.GetNicksByChannel(target)

	if len(users) > 0 {
		server.SendMessage(
			fmt.Sprintf(":%s 353 %s = %s :%s", server.name, user.Nick, target, strings.Join(users, " ")), user)
	}

	server.SendMessage(
		fmt.Sprintf(":%s 366 %s %s :End of /NAMES list", server.name, user.Nick, target), user)
}

func listHandler(server *Server, user *User, msg string) {
	parameters := strings.Replace(msg, "LIST", "", 1)
	parameters = strings.TrimPrefix(parameters, " ")

	// Channel list header
	server.SendMessage(fmt.Sprintf(":%s 321 %s Channel :Users Name", server.name, user.UserName), user)

	channels := server.userManager.GetAllChannels()

	// First if parameters is empty return all channel
	if parameters == "" {
		for _, channel := range channels {
			server.SendMessage(fmt.Sprintf(":%s 322 %s %s %d :%s", server.name, user.UserName, channel.name, len(channel.clients), channel.topic), user)
		}
	}

	// Second possible parameters are a list of channel names
	params_channels := strings.Split(parameters, ",")

	if len(channels) > 0 {
		for _, channel := range params_channels {
			channel_count := len(channels[channel].clients)
			server.SendMessage(fmt.Sprintf(":%s 322 %s %s %d :Topic", server.name, user.UserName, channel, channel_count), user)
		}
	}

	// TODO ELIST params. First we ned to define RPL_ISUPPORT ELIST

	// Channel list End of list
	server.SendMessage(fmt.Sprintf(":%s 323 %s :End of /LIST", server.name, user.UserName), user)
}

func quitHandler(server *Server, user *User, msg string) {
	parts := strings.Split(msg, ":")
	reason := parts[1]

	server.SendMessage("ERROR :"+reason, user)

	server.userManager.Quit(user)
}

func passHandler(server *Server, user *User, msg string) {
	server.SendMessage(ResolveErrorCommand(ERR_ALREADYREGISTERED, server.name, "PASS", ""), user)
}

func operHandler(server *Server, user *User, msg string) {
	// TODO
}

func partHandler(server *Server, user *User, msg string) {
	if !user.Registered {
		return
	}

	parts := strings.Split(msg, " ")

	if len(parts) <= 1 {
		server.SendMessage(ResolveErrorCommand(ERR_NEEDMOREPARAMS, server.name, "PART", ""), user)
		return
	}

	channels := parts[1]

	reason := "No reason"
	if len(parts) == 3 {
		reason = parts[2]
	}

	for channel := range strings.SplitSeq(channels, ",") {
		err := server.userManager.PartChannel(channel, user)

		if err != nil {
			if errors.Is(err, ErrNoSuchChannel) {
				server.SendMessage(ResolveErrorCommand(ERR_NOSUCHCHANNEL, server.name, "PART", channel), user)
			} else if errors.Is(err, ErrNotOnChannel) {
				server.SendMessage(ResolveErrorCommand(ERR_NOTONCHANNEL, server.name, "PART", channel), user)
			}

			continue
		}

		server.BroadCastChannel(fmt.Sprintf(":%s PART %s :%s", server.name, channel, reason), channel)
	}
}

func topicHandler(server *Server, user *User, msg string) {
	parts := strings.SplitN(msg, " ", 3)

	if len(parts) < 2 || parts[1] == "" {
		server.SendMessage(fmt.Sprintf(":%s 461 %s TOPIC :Not enough parameters", server.name, user.Nick), user)
		return
	}

	channelKey := parts[1]
	topic := strings.TrimPrefix(parts[2], ":")

	channel := server.userManager.channels[channelKey]

	if channel == nil {
		server.SendMessage(ResolveErrorCommand(ERR_NOSUCHCHANNEL, server.name, "TOPIC", channelKey), user)
		return
	}

	if _, ok := channel.clients[user.Id]; !ok {
		server.SendMessage(ResolveErrorCommand(ERR_NOTONCHANNEL, server.name, "TOPIC", channelKey), user)
		return
	}

	if len(parts) == 2 { // Only to read topic
		if channel.topic == "" {
			server.SendMessage(fmt.Sprintf(":%s 331 %s %s :No topic is set", server.name, user.Nick, channelKey), user)
			return
		}
		server.SendMessage(fmt.Sprintf(":%s 332 %s %s :%s", server.name, user.Nick, channelKey, channel.topic), user)
		server.SendMessage(fmt.Sprintf(":%s 333 %s %s %s %d", server.name, user.Nick, channelKey, user.Nick, time.Now().Unix()), user)
		return
	}

	if topic == channel.topic {
		server.SendMessage(fmt.Sprintf(":%s 331 %s :No topic is set", server.name, channelKey), user)
		return
	}

	// TODO check oper privilage and also channel modes if its get implemented on the future
	channel.topic = topic
	channel.topicSetBy = user.Nick
	channel.topicSetAt = time.Now().Unix()

	server.BroadCastChannel(fmt.Sprintf(":%s!%s@%s TOPIC %s :%s", user.Nick, user.UserName, server.name, channelKey, channel.topic), channelKey)
}

// Util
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

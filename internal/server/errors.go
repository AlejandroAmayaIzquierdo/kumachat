package server

import (
	"errors"
	"fmt"
)

type ErrorCommand int

const (
	ERR_NOSUCHCHANNEL     ErrorCommand = 403
	ERR_CANNOTSENDTOCHAN  ErrorCommand = 404
	ERR_NORECIPIENT       ErrorCommand = 411
	ERR_NOTONCHANNEL      ErrorCommand = 442
	ERR_NEEDMOREPARAMS    ErrorCommand = 461
	ERR_ALREADYREGISTERED ErrorCommand = 462
	ERR_CHANOPRIVSNEEDED  ErrorCommand = 482
)

var ErrNoNickName = errors.New("User nickname isn´t set yet")
var ErrNoUserName = errors.New("UserName isn´t set yet")
var ErrNickAlreadyUsed = errors.New("Nickname already used")
var ErrCommandNotFound = errors.New("Command Not Found")
var ErrAuthFormatMsg = errors.New("Authenticated Message format is wrong")
var ErrNoSuchChannel = errors.New("No such channel")
var ErrNotOnChannel = errors.New("User not on thatn channel")

func ResolveErrorCommand(code ErrorCommand, client_name, command, channel string) string {
	var toReturn string
	switch code {
	case ERR_CHANOPRIVSNEEDED:
		toReturn = fmt.Sprintf("%s %s :You're not channel operator", client_name, channel)
	case ERR_NOTONCHANNEL:
		toReturn = fmt.Sprintf("%s %s :You're not on that channel", client_name, channel)
	case ERR_NOSUCHCHANNEL:
		toReturn = fmt.Sprintf("%s %s :No such channel", client_name, channel)
	case ERR_ALREADYREGISTERED:
		toReturn = fmt.Sprintf("%s :You may not reregister", client_name)
	case ERR_NEEDMOREPARAMS:
		toReturn = fmt.Sprintf("%s %s :Not enough parameters", client_name, command)
	case ERR_CANNOTSENDTOCHAN:
		toReturn = fmt.Sprintf("%s %s :Cannot send to channel", client_name, channel)
	case ERR_NORECIPIENT:
		toReturn = fmt.Sprintf("%s :No recipient given (%s)", client_name, command)
	}

	return toReturn
}

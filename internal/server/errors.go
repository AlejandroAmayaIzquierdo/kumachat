package server

import (
	"errors"
	"fmt"
)

type ErrorCommand int

const (
	ERR_CANNOTSENDTOCHAN  ErrorCommand = 404
	ERR_NORECIPIENT       ErrorCommand = 411
	ERR_NEEDMOREPARAMS    ErrorCommand = 461
	ERR_ALREADYREGISTERED ErrorCommand = 462
)

var ErrNoNickName = errors.New("User nickname isn´t set yet")
var ErrNoUserName = errors.New("UserName isn´t set yet")
var ErrNickAlreadyUsed = errors.New("Nickname already used")
var ErrCommandNotFound = errors.New("Command Not Found")
var ErrAuthFormatMsg = errors.New("Authenticated Message format is wrong")

func ResolveErrorCommand(code ErrorCommand, client_name, command, channel string) string {
	var toReturn string
	switch code {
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

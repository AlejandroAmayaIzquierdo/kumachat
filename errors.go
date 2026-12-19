package main

import (
	"errors"
	"fmt"
)

type ErrorCommand int

const (
	ERR_NEEDMOREPARAMS    ErrorCommand = 461
	ERR_ALREADYREGISTERED ErrorCommand = 462
)

var ErrNoNickName = errors.New("User nickname isn´t set yet")
var ErrNoUserName = errors.New("UserName isn´t set yet")
var ErrNickAlreadyUsed = errors.New("Nickname already used")
var ErrCommandNotFound = errors.New("Command Not Found")

func ResolveErrorCommand(code ErrorCommand, client_name, command string) string {
	var toReturn string
	switch code {
	case ERR_ALREADYREGISTERED:
		toReturn = fmt.Sprintf("%s :You may not reregister", client_name)
	case ERR_NEEDMOREPARAMS:
		toReturn = fmt.Sprintf("%s %s :Not enough parameters", client_name, command)
	}

	return toReturn
}

package main

import (
	"errors"
)

type UserManager struct {
	index int
	users map[string]*User // by nick name
}

var ErrNoNickName = errors.New("User nickname isn´t set yet")
var ErrNoUserName = errors.New("UserName isn´t set yet")
var ErrNickAlreadyUsed = errors.New("Nickname already used")

func (manager *UserManager) Add(user *User) error {

	if user.Nick == "" {
		return ErrNoNickName
	}

	if user.UserName == "" {
		return ErrNoUserName
	}

	_, exist := manager.users[user.Nick]

	if exist {
		return ErrNickAlreadyUsed
	}
	user.Id = manager.index
	manager.index++

	manager.users[user.Nick] = user

	return nil
}

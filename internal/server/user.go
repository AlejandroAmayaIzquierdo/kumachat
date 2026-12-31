package server

import (
	"net"
	"uuid"
)

type User struct {
	Id       uuid.UUID
	Nick     string
	UserName string
	RealName string

	buffAuth string

	Authorization  string
	Authenticating bool
	Authenticated  bool
	Registered     bool

	conn        net.Conn
	cur_channel *Channel // TODO pueden tener más de un canal
}

type Users []User

func (user *User) ShouldUserBeRegister() bool {
	return user.Authenticated && !user.Authenticating && user.Nick != "" && user.UserName != "" && !user.Registered
}

package server

import "net"

type User struct {
	Id       int
	Nick     string
	UserName string
	RealName string

	buffAuth string

	Authorization  string
	Authenticating bool
	Authenticated  bool
	Registered     bool

	conn    net.Conn
	channel string
}

type Users []User

func (user *User) ShouldUserBeRegister() bool {
	return user.Authenticated && !user.Authenticating && user.Nick != "" && user.UserName != "" && !user.Registered
}

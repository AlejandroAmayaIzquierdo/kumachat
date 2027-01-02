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

	conn     net.Conn
	channels map[string]*Channel
}

type Users []User

func NewUser(conn net.Conn) *User {
	return &User{conn: conn, Id: uuid.NewV7(), channels: map[string]*Channel{}}
}

func (user *User) ShouldUserBeRegister() bool {
	return user.Authenticated && !user.Authenticating && user.Nick != "" && user.UserName != "" && !user.Registered
}

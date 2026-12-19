package main

import "net"

type User struct {
	Id       int
	Nick     string
	UserName string
	RealName string

	Registered bool

	conn    net.Conn
	channel string
}

type Users []User

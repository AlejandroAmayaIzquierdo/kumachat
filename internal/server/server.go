package server

import (
	"bufio"
	"database/sql"
	"errors"
	"fmt"
	"io"
	sqlite "kumachat/internal/store"
	"log"
	"net"
	"slices"
	"strings"
)

type Server struct {
	name        string
	userManager *UserManager
	listener    net.Listener
	db          *sql.DB
}

func NewServer(name string) (*Server, error) {

	listener, err := net.Listen("tcp", ":6667")

	if err != nil {
		return nil, err
	}

	db, err := sqlite.InitDb()

	if err != nil {
		return nil, err
	}

	server := &Server{
		name:        name,
		listener:    listener,
		userManager: NewUserManager(),
		db:          db,
	}

	return server, nil
}

func (server *Server) Run() {
	listener := server.listener
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}

		go server.handleConnection(conn)
	}
}

func (server *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	user := NewUser(conn)

	reader := bufio.NewReader(conn)
	for {
		message, err := reader.ReadString('\n')

		if err != nil && err == io.EOF {
			log.Printf("Quiting user %s", user.Nick)
			server.userManager.Quit(user)
			return // Quit user
		}

		if err != nil && err != io.EOF {
			log.Printf("Read error: %v\n", err)
			return
		}

		message = strings.TrimSuffix(message, "\r\n")
		log.Printf("Message incoming: %s\n", message)
		command, err := ResolveCommand(message)
		if err != nil {
			log.Printf("Error while resolving the command")
			continue
		}
		command_key := command.command
		if !user.Registered && !slices.Contains(ALLOW_UNREGISTERED_COMMANDS, command_key) {
			// Si no esta registrado y manda un commando no permitido para no registrados
			server.SendMessage(":"+server.name+" :You have not registered", user)
			return
		}

		command.handler(server, user, message)

		if command_key == "QUIT" {
			return
		}

		if user.ShouldUserBeRegister() {
			server.RegisterUser(user)
		}
	}
}

func (server *Server) RegisterUser(user *User) {
	err := server.userManager.Add(user)

	if err != nil {
		if errors.Is(err, ErrNickAlreadyUsed) {
			server.SendMessage(ResolveErrorCommand(ERR_ALREADYREGISTERED, server.name, "", ""), user)
		}

		return
	}

	user.Registered = true
	server.SendMessage(":"+server.name+" 001 "+user.Nick+" :Wake the fuck up samurai. We have a city to burn", user)

	// RPL_ISUPPORT
	server.SendMessage(fmt.Sprintf(":localhost 005 %s CHANTYPES=# CASEMAPPING=ascii :are supported by this server", user.Nick), user)
}

// Util
func (server *Server) SendMessage(msg string, target *User) {
	message := fmt.Sprintf("%s\r\n", msg)

	log.Printf("Message send %s", message)
	target.conn.Write([]byte(message))
}
func (server *Server) BroadCastMessage(msg string, origin *User) {
	manager := server.userManager

	for _, user := range manager.users {
		if user.Id == origin.Id {
			continue
		}
		server.SendMessage(msg, user)
	}
}
func (server *Server) BroadCastChannelWithOrigin(msg string, channel string, origin *User) {
	current_users := server.userManager.GetByChannel(channel)

	for _, user := range current_users {
		if user.Id == origin.Id {
			continue
		}
		server.SendMessage(msg, user)
	}
}

func (server *Server) BroadCastChannel(msg string, channel string) {
	current_users := server.userManager.GetByChannel(channel)

	for _, user := range current_users {
		server.SendMessage(msg, user)
	}
}

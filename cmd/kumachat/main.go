package main

import (
	irc "kumachat/internal/server"
	"log"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal(err)
	}

	server, err := irc.NewServer("localhost")

	if err != nil {
		panic(err)
	}

	server.Run()
}

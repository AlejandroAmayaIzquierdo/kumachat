package main

import (
	"errors"
	"flag"
	"log"

	sqlite "kumachat/internal/store"

	"github.com/joho/godotenv"
)

func main() {
	flag.Parse()
	actionType := flag.Arg(0)

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal(err)
	}

	db, err := sqlite.InitDb()

	if err != nil {
		log.Fatal("Database couldn´t be initialize")
		return
	}
	defer db.Close()

	switch actionType {
	case "adduser":
		user := flag.Arg(1)
		pass := flag.Arg(2)

		if user == "" || pass == "" {
			log.Fatal("User and password params are required")
			break
		}

		err = sqlite.InserUser(db, user, pass)

		if err != nil {
			if errors.Is(err, sqlite.ErrUserAlreadyUsed) {
				log.Print("User already exist")
			} else {
				log.Fatal(err)
			}
			break
		}

		log.Print("User successfully save on the db")
	case "verifyuser":
		user := flag.Arg(1)
		pass := flag.Arg(2)

		if user == "" || pass == "" {
			log.Fatal("User and password params are required")
			break
		}

		ok, err := sqlite.VerifyPass(db, user, pass)

		if err != nil {
			log.Fatal(err)
			break
		}

		if ok {
			log.Printf("Password is correct")
		} else {
			log.Printf("Password is wrong")
		}
	default:
		log.Fatalf("No acction exist for %s", actionType)
	}
}

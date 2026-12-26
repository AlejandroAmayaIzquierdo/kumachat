package store

import (
	"database/sql"
	"errors"
	"log"

	"github.com/matthewhartstonge/argon2"
	_ "github.com/mattn/go-sqlite3"
)

const DB_NAME = "kuma.db"

func InitDb() (*sql.DB, error) {
	var err error
	db, err := sql.Open("sqlite3", "./"+DB_NAME)

	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	createUserTableQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE,
		pass TEXT
	);
	`
	_, err = db.Exec(createUserTableQuery)

	if err != nil {
		log.Fatal(err)
		return nil, err
	}
	//log.Println("Table 'users' created successfully!")

	return db, nil
}

func InserUser(db *sql.DB, userName, pass string) error {
	checkifexistQuery := `SELECT 1 FROM users WHERE name = ?`
	var id int
	err := db.QueryRow(checkifexistQuery, userName).Scan(&id)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if id == 1 {
		return ErrUserAlreadyUsed
	}

	insertQuery := `INSERT INTO users(name,pass) VALUES (?,?)`

	argon := argon2.DefaultConfig()

	encodedPass, err := argon.HashEncoded([]byte(pass))

	if err != nil {
		log.Fatal("Error while encoding password")
		return err
	}

	_, err = db.Exec(insertQuery, userName, string(encodedPass))

	if err != nil {
		return err
	}

	return nil
}

func VerifyPass(db *sql.DB, userName, pass string) (bool, error) {
	query := `SELECT pass FROM users WHERE name = ?` // TODO separar el get o el exist de estas funciones

	var encodedPass string
	err := db.QueryRow(query, userName).Scan(&encodedPass)

	if err != nil {
		log.Print("User not exist")
		return false, err
	}

	ok, err := argon2.VerifyEncoded([]byte(pass), []byte(encodedPass))

	log.Printf("Verifing encoded pass %s with pass %s and is %t", encodedPass, pass, ok)

	if err != nil {
		log.Print("Error VerifyEncoded")
		return false, err
	}

	return ok, nil
}

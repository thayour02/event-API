package main

import (
	"database/sql"
	"log"
	"os"
	_"github.com/mattn/go-sqlite3"
	"github.com/golang-migrate/migrate/v4"
	sqlite3m "github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide a migration direction:'up' or 'down'")
	}

	direction := os.Args[1]

	db, err := sql.Open("sqlite3", "./database.db")

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	instance,err :=  sqlite3m.WithInstance(db, &sqlite3m.Config{})

	if err != nil {
		log.Fatal(err)
	}

	fSrc, err := (&file.File{}).Open("./cmd/migrate/migrations")

	if err != nil {
		log.Fatal(err)
	}

	m, err := migrate.NewWithInstance("file", fSrc, "sqlite3", instance)
	if err != nil {
		log.Fatal(err)
	}


	switch direction {
	case "up":
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}
	case "down":
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}
		default:
			log.Fatal("Invalid migration direction. Use 'up' or 'down'")
	}
	

}
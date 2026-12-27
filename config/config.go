package config

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func ConnectDB() *sql.DB {
	connStr := "postgres://fazil:secret@localhost:5432/commerce?sslmode=disable"
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatalf("Db Initialization err ... ", err)
	}

	ctxt, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()
	if err := db.PingContext(ctxt); err != nil {
		log.Fatalf("Error connecting DB ...", err)
	}

	log.Println("Database connection established...")

	return db

}

package main

import (
	"database/sql"
	"log"
)

func getUsers(db *sql.DB) []User {
	query := "select * from users;"
	rows, err := db.Query(query)
	if err != nil {
		log.Fatalf("Failed retrieving data %s", err)
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var user User
		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
		)
		if err != nil {
			log.Fatalf("error scanning row... %s", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		log.Fatalf("error in row... %s", err)
	}

	return users
}

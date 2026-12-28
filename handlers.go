package main

import (
	"database/sql"
	//"log"
)

func getUsers(db *sql.DB) ([]User, error) {
	query := "select * from users;"
	rows, err := db.Query(query)
	if err != nil {
		return []User{}, err
		// log.Fatalf("Failed retrieving data %s", err)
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
			return []User{}, err
			// log.Fatalf("error scanning row... %s", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return []User{}, err
		// log.Fatalf("error in row... %s", err)
	}

	return users, nil
}

func addUser(db *sql.DB, user User) (int, error) {
	query := "insert into users(name,email) values($1,$2) Returning ID;"
	var id int
	err := db.QueryRow(query, user.Name, user.Email).Scan(&id)

	if err != nil {
		return -1, err
	}

	return id, nil

}

func updateUser(db *sql.DB) (bool, error) {
	query := "update users set name=$1 where id=$2"

	_, err := db.Exec(query, "mohamed fayas maraicar", 3)

	if err != nil {
		return false, err
	}
	//count,err := res.RowsAffected()
	//log.Printf("count ",count); //this prints this "count %!(EXTRA int64=1)"
	// if err != nil {
	// 	return false, err
	// }
	return true, nil
}

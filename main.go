package main

import (
	"db-connection/config"
	"fmt"
)

func main() {
	db := config.ConnectDB()

	users := getUsers(db);

	for i, u := range users {
		fmt.Println(i+1, ". "+u.Name+" ", u.Email)
	}

}

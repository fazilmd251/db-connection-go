package main

import (
	"db-connection/config"
	"fmt"
	"log"
)

func main() {
	db := config.ConnectDB()

	// user:=User{
	// 	ID: 0,
	// 	Name: "fayas",
	// 	Email: "Fayas123@gmail.com",
	// }

	// _,addUSerErr:=addUser(db,user);
	// if(addUSerErr!=nil){
	// 	log.Fatalf("Error adding user %s",addUSerErr);
	// }

	updateUser(db)
	users, err := getUsers(db)

	if err != nil {
		log.Fatalf("Error getting users %s", err)
	}

	for i, u := range users {
		fmt.Println(i+1, ". "+u.Name+" ", u.Email)
	}

}

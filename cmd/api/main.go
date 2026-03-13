package main

import (
	"log"
	"simplebank/pkg/database"
)

func main() {
	log.Println("Starting API")
	db, err := database.Connect()
	if err != nil {
		log.Fatal("Failed to connect database: ", err)
	}
	log.Println("Connected to database")
	log.Println(db)
}

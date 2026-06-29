package main

import (
	"Assignment_1/src"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err!=nil{
		log.Fatal("No Values Loaded")
	}

	app := src.SetupApp()

	port  := os.Getenv("PORT")
	if port == "" {

		log.Fatal("Port not retrived!!")
		
	}

	fmt.Println("Server Started on Port" + port)

	err := app.Listen(port)

	if err!=nil {
		log.Fatal(err)
		
	}



}
package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/rsksmart/rsk-go-cli/cmd"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	log.Println("Loaded .env file")
	log.Println("RPC_URL:", os.Getenv("RPC_URL"))
	cmd.Execute()
}

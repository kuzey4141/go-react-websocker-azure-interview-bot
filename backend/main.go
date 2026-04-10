package main

import (
	"fmt"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {

	errLoad := godotenv.Load()
	if errLoad != nil {
		fmt.Println("Warning: .env file not found. (This is normal if the app is running on Azure.)")
	}

	http.HandleFunc("/ws", handleConnections)

	fmt.Println("Starting Go WebSocket server...")
	fmt.Println("Listening on ws://localhost:8080/ws.")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic("An error occurred while starting the server: " + err.Error())
	}
}

package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	fmt.Println("A client is attempting to connect to /ws...")

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Upgrade error:", err)
		return
	}
	defer ws.Close()

	fmt.Println("Client connected successfully. Running in LLM mode...")

	go func() {
		aiMessage, err := callAzureOpenAI("Hello")
		if err != nil {
			ws.WriteMessage(websocket.TextMessage, []byte("An error occurred while starting the AI: "+err.Error()))
		} else {
			ws.WriteMessage(websocket.TextMessage, []byte(aiMessage))
		}
	}()

	for {
		_, userMessageBytes, err := ws.ReadMessage()
		if err != nil {
			fmt.Println("Read error (connection closed):", err)
			break
		}

		fmt.Printf("Message received: %s\n", string(userMessageBytes))

		aiResponse, err := callAzureOpenAI(string(userMessageBytes))
		if err != nil {
			fmt.Println("AI error:", err)
			ws.WriteMessage(websocket.TextMessage, []byte("Could not get a response from the AI: "+err.Error()))
			continue
		}

		err = ws.WriteMessage(websocket.TextMessage, []byte(aiResponse))
		if err != nil {
			fmt.Println("Write error:", err)
			break
		}
	}
}

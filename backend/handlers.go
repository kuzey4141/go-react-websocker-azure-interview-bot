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
	fmt.Println("Birisi /ws adresine bağlanmaya çalışıyor...")

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Upgrade hatası:", err)
		return
	}
	defer ws.Close()

	fmt.Println("İstemci başarıyla bağlandı! LLM Modunda...")

	go func() {
		aiMessage, err := callAzureOpenAI("Merhaba")
		if err != nil {
			ws.WriteMessage(websocket.TextMessage, []byte("Yapay zeka başlatılırken hata oluştu: "+err.Error()))
		} else {
			ws.WriteMessage(websocket.TextMessage, []byte(aiMessage))
		}
	}()

	for {
		_, userMessageBytes, err := ws.ReadMessage()
		if err != nil {
			fmt.Println("Okuma hatası (bağlantı kapandı):", err)
			break
		}

		fmt.Printf("Mesaj alındı: %s\n", string(userMessageBytes))

		aiResponse, err := callAzureOpenAI(string(userMessageBytes))
		if err != nil {
			fmt.Println("Yapay zeka hatası:", err)
			ws.WriteMessage(websocket.TextMessage, []byte("Yapay zekadan cevap alınamadı: "+err.Error()))
			continue
		}

		err = ws.WriteMessage(websocket.TextMessage, []byte(aiResponse))
		if err != nil {
			fmt.Println("Yazma hatası:", err)
			break
		}
	}
}

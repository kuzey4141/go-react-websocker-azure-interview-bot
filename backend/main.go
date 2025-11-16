package main

import (
	"fmt"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {

	errLoad := godotenv.Load()
	if errLoad != nil {
		fmt.Println("Uyarı: .env dosyası bulunamadı. (Eğer Azure'daysak bu normaldir)")
	}

	http.HandleFunc("/ws", handleConnections)

	fmt.Println("Go WebSocket Sunucusu başlıyor...")
	fmt.Println("ws://localhost:8080/ws adresinde dinlemede.")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic("Sunucu başlatılırken hata oluştu: " + err.Error())
	}
}

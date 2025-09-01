package main

import (
	"log"
	"net/http"

	"go-chat/internal/chat"
)

func main() {
	chat := chat.InitService()

	log.Println("Server started at http://localhost:3000")
	err := http.ListenAndServe("0.0.0.0:3000", chat)
	if err != nil {
		log.Printf("Could not start http server: %v\n", err)
	}
}

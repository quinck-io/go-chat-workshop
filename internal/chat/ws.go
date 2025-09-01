package chat

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// ServeWS handles websocket requests from the peer.
func ServeWS(chat *Chat, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade error: %v", err)
		return
	}
	name := r.URL.Query().Get("name")
	client := &Client{chat: chat, conn: conn, send: make(chan []byte, 256), name: name}
	client.chat.register <- client

	go client.WritePump()
	go client.ReadPump()
}

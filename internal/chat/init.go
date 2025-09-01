package chat

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
)

//go:embed web/*
var webFS embed.FS

func InitService() http.Handler {

	chat := NewChat()

	mux := http.NewServeMux()

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ServeWS(chat, w, r)
	})

	if subFS, err := fs.Sub(webFS, "web"); err == nil {
		mux.Handle("/", http.FileServer(http.FS(subFS)))
		log.Printf("serving embedded static files at /")
	}

	go chat.Run()

	return mux
}

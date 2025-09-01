package chat

import (
	"encoding/json"
	"log"
)

// Chat manages chat clients and broadcasts.
type Chat struct {
	clients    map[*Client]bool
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
}

func NewChat() *Chat {
	return &Chat{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run processes register/unregister/broadcast events.
func (s *Chat) Run() {
	for {
		select {
		case c := <-s.register:
			s.clients[c] = true
			log.Printf("client connected: %s", c.name)
		case c := <-s.unregister:
			if _, ok := s.clients[c]; ok {
				delete(s.clients, c)
				close(c.send)
				log.Printf("client disconnected: %s", c.name)
			}
		case msg := <-s.broadcast:
			msgBytes, err := json.Marshal(msg)
			if err != nil {
				log.Printf("error marshalling message: %v", err)
				continue
			}
			for c := range s.clients {
				select {
				case c.send <- msgBytes:
				default:
					// If a client's send buffer is full, drop it.
					close(c.send)
					delete(s.clients, c)
					log.Printf("client dropped (slow): %s", c.name)
				}
			}
		}
	}
}

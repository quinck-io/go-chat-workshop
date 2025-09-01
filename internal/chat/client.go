package chat

import (
	"bytes"
	"log"

	"github.com/gorilla/websocket"
)

// Client is a middleman between the websocket connection and the server.
type Client struct {
	chat *Chat
	conn *websocket.Conn
	send chan []byte
	name string
}

// ReadPump pumps messages from the websocket connection to the server.
func (c *Client) ReadPump() {
	defer func() {
		c.chat.unregister <- c
		err := c.conn.Close()
		if err != nil {
			log.Printf("connection close error: %v", err)
		}
	}()
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("read error: %v", err)
			}
			break
		}
		message = bytes.TrimSpace(message)
		if len(message) == 0 {
			continue
		}
		msg := NewMessage(c.name, string(message))
		c.chat.broadcast <- msg
	}
}

// WritePump pumps messages from the server to the websocket connection.
func (c *Client) WritePump() {
	for {
		message, ok := <-c.send
		if !ok {
			// The server closed the channel.
			err := c.conn.WriteMessage(websocket.CloseMessage, []byte{})
			if err != nil {
				log.Printf("write close error: %v", err)
			}
			return
		}

		err := c.conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Printf("write error: %v", err)
			return
		}
	}
}

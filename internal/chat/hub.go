package chat

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Hub struct {
	Clients   map[*websocket.Conn]bool
	Broadcast chan []byte
	Mu        sync.Mutex // The Lock!
}

func NewHub() *Hub {
	return &Hub{
		Clients:   make(map[*websocket.Conn]bool),
		Broadcast: make(chan []byte),
	}
}

func (h *Hub) Run() {
	for {
		msg := <-h.Broadcast
		h.Mu.Lock() // Lock before reading the map
		for client := range h.Clients {
			client.WriteMessage(websocket.TextMessage, msg)
		}
		h.Mu.Unlock() // Unlock when done
	}
}

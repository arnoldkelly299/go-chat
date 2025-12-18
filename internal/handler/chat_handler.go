package handler

import (
	"go-chat/internal/chat"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func ChatHandler(h *chat.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, _ := upgrader.Upgrade(w, r, nil)

		h.Mu.Lock()
		h.Clients[conn] = true
		h.Mu.Unlock()

		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				h.Mu.Lock()
				delete(h.Clients, conn)
				h.Mu.Unlock()
				break
			}
			h.Broadcast <- msg
		}
	}
}

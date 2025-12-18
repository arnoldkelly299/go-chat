package main

import (
	"fmt"
	"go-chat/internal/chat" // This imports your Hub logic
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// 1. YOUR MAIN FUNCTION (The Entry Point)
func main() {
	// Create the Hub
	myHub := chat.NewHub()

	// Start the Hub in the background
	go myHub.Run()

	// Set up the route
	http.HandleFunc("/ws", ChatHandler(myHub))

	fmt.Println("🚀 Professional Chat Backend running on :8081")

	// Start the server
	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		fmt.Printf("Server failed: %s\n", err)
	}
}

// 2. YOUR HANDLER (The Logic)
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

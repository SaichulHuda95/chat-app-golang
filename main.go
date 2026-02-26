package main

import (
	"chat-app/controllers"
	"chat-app/websocket"

	"github.com/gin-gonic/gin"
)

func main() {
	// Membuat router Gin dengan logger dan recovery middleware
	r := gin.Default()

	// Membuat hub websocket
	hub := websocket.NewHub()
	// Jalankan hub dalam goroutine agar tidak blocking
	go hub.Run()

	// Endpoint untuk websocket
	r.GET("/ws", controllers.ChatController(hub))

	// Jalankan server di port 9090
	r.Run(":9090")
}

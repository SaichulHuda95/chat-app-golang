package controllers

import (
	"chat-app/websocket"

	"github.com/gin-gonic/gin"
)

// ChatController adalah endpoint untuk koneksi websocket
// Endpoint ini akan dipanggil ketika client akses /ws
func ChatController(hub *websocket.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Panggil ServeWs untuk handle websocket
		websocket.ServeWs(hub, c.Writer, c.Request)
	}
}

package websocket

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

// Upgrader digunakan untuk mengubah koneksi HTTP biasa
// menjadi koneksi WebSocket
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Untuk development kita izinkan semua origin
		// Di production sebaiknya dibatasi domain tertentu
		return true
	},
}

// Client merepresentasikan satu user yang terkoneksi
type Client struct {
	Conn *websocket.Conn // koneksi websocket ke client
	Send chan []byte     // channel untuk mengirim pesan ke client
}

// Hub adalah pusat kontrol semua client
// Semua client yang connect akan disimpan di sini
type Hub struct {
	Clients    map[*Client]bool // daftar client aktif
	Register   chan *Client     // channel untuk client baru
	Unregister chan *Client     // channel untuk client disconnect
	Broadcast  chan []byte      // channel untuk broadcast pesan ke semua client
}

// NewHub digunakan untuk inisialisasi hub
func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[*Client]bool), // inisialisasi map
		Register:   make(chan *Client),     // inisialisasi channel
		Unregister: make(chan *Client),
		Broadcast:  make(chan []byte),
	}
}

// Run adalah "otak" dari sistem websocket
// Fungsi ini akan berjalan terus menerus untuk menangani semua event
func (h *Hub) Run() {
	for {
		select {
		// Jika ada client baru
		case client := <-h.Register:
			log.Println("Client connected. Total:", len(h.Clients))
			h.Clients[client] = true

			// Jika ada client disconnect
		case client := <-h.Unregister:
			log.Println("Client disconnected. Total:", len(h.Clients))
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)
			}

			// Jika ada pesan masuk untuk dibroadcast
		case message := <-h.Broadcast:
			log.Println("Broadcast message:", string(message))
			for client := range h.Clients {
				select {
				// Kirim pesan ke setiap client
				case client.Send <- message:
					// Jika client tidak responsif, hapus
				default:
					close(client.Send)
					delete(h.Clients, client)
				}
			}

		}
	}
}

// ServeWs digunakan untuk handle koneksi baru
func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// Upgrade HTTP ke WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	// Buat object client baru
	client := &Client{
		Conn: conn,
		Send: make(chan []byte),
	}

	// Daftarkan client ke hub
	hub.Register <- client

	// Jalankan goroutine untuk baca dan tulis pesan
	go client.readPump(hub)
	go client.writePump()
}

// readPump bertugas membaca pesan dari client
func (c *Client) readPump(hub *Hub) {
	// Jika koneksi selesai, unregister client
	defer func() {
		hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		// Baca pesan dari websocket
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		// Kirim pesan ke channel broadcast
		hub.Broadcast <- message
	}
}

// writePump bertugas mengirim pesan ke client
func (c *Client) writePump() {
	defer c.Conn.Close()

	for message := range c.Send {
		// Kirim pesan sebagai text message
		err := c.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			break
		}
	}
}

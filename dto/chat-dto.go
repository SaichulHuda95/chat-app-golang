package dto

// Message merepresentasikan struktur data chat
// Struct ini nanti dipakai untuk format JSON
type ChatMessage struct {
	// Username adalah nama pengirim pesan
	Username string `json:"username"`
	// Message adalah isi pesan yang dikirim user
	Message string `json:"message"`
}

# 💬 Realtime Web Chat - Golang + Gin + WebSocket

Aplikasi chat realtime berbasis web menggunakan:

- Golang
- Gin Framework
- Gorilla WebSocket
- HTML + Bootstrap

Project ini dibuat untuk pembelajaran dasar WebSocket dengan arsitektur yang clean dan scalable.

==============Install Dependencies==============

# Gin

go get -u github.com/gin-gonic/gin

# Gorilla WebSocket

go get github.com/gorilla/websocket

===========Konsep Sistem===========
Arsitektur menggunakan:
• Hub → pusat kontrol semua client
• Client → representasi 1 user
• Channel → komunikasi antar goroutine
• Goroutine → concurrency

Flow sistem: 1. Client connect ke /ws 2. Server upgrade HTTP → WebSocket 3. Client masuk ke Hub 4. Client kirim pesan 5. Hub broadcast ke semua client

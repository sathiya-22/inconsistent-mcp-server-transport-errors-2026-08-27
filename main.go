package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
)

var (
	listenAddr      = flag.String("listen-addr", ":9000", "Address to listen on for client connections")
	targetAddr      = flag.String("target-addr", "localhost:8080", "Address of the actual MCP server")
	disconnectChance = flag.Float64("disconnect-chance", 0.0, "Probability (0.0-1.0) of disconnecting a client after a message")
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for proxying
	},
}

func main() {
	flag.Parse()
	rand.Seed(time.Now().UnixNano())

	log.Printf("MCP Monitor Proxy starting...")
	log.Printf("Listening for clients on %s", *listenAddr)
	log.Printf("Proxying to target MCP server at ws://%s", *targetAddr)
	if *disconnectChance > 0 {
		log.Printf("Artificial disconnect chance: %.2f", *disconnectChance)
	}

	http.HandleFunc("/", proxyHandler)
	log.Fatal(http.ListenAndServe(*listenAddr, nil))
}

func proxyHandler(w http.ResponseWriter, r *http.Request) {
	clientID := fmt.Sprintf("%s-%s", r.RemoteAddr, time.Now().Format("150405"))
	log.Printf("[%s] New client connection request from %s", clientID, r.RemoteAddr)

	// Upgrade client connection to WebSocket
	clientConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[%s] Failed to upgrade client connection: %v", clientID, err)
		return
	}
	defer clientConn.Close()
	log.Printf("[%s] Client connection established", clientID)

	// Connect to target MCP server
	targetURL := url.URL{Scheme: "ws", Host: *targetAddr, Path: r.URL.Path}
	targetConn, _, err := websocket.DefaultDialer.Dial(targetURL.String(), nil)
	if err != nil {
		log.Printf("[%s] Failed to connect to target MCP server %s: %v", clientID, targetURL.String(), err)
		clientConn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "Target server unavailable"))
		return
	}
	defer targetConn.Close()
	log.Printf("[%s] Connected to target MCP server %s", clientID, targetURL.String())

	// Channel to signal when one side closes
	done := make(chan struct{})

	// Client to Target
	go func() {
		defer close(done)
		defer log.Printf("[%s] Client->Target goroutine finished", clientID)
		for {
			mt, message, err := clientConn.ReadMessage()
			if err != nil {
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					log.Printf("[%s] Client closed connection normally: %v", clientID, err)
				} else {
					log.Printf("[%s] Error reading from client: %v", clientID, err)
				}
				return
			}
			log.Printf("[%s] Client->Target (%d bytes): %s", clientID, len(message), truncateMessage(message))

			err = targetConn.WriteMessage(mt, message)
			if err != nil {
				log.Printf("[%s] Error writing to target: %v", clientID, err)
				return
			}
			if *disconnectChance > 0 && rand.Float64() < *disconnectChance {
				log.Printf("[%s] !!! Simulating unexpected client disconnect !!!", clientID)
				clientConn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseAbnormalClosure, "Simulated disconnect"))
				return
			}
		}
	}()

	// Target to Client
	go func() {
		defer close(done)
		defer log.Printf("[%s] Target->Client goroutine finished", clientID)
		for {
			mt, message, err := targetConn.ReadMessage()
			if err != nil {
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					log.Printf("[%s] Target closed connection normally: %v", clientID, err)
				} else {
					log.Printf("[%s] Error reading from target: %v", clientID, err)
				}
				return
			}
			log.Printf("[%s] Target->Client (%d bytes): %s", clientID, len(message), truncateMessage(message))

			err = clientConn.WriteMessage(mt, message)
			if err != nil {
				log.Printf("[%s] Error writing to client: %v", clientID, err)
				return
			}
		}
	}()

	// Wait for either connection to close
	<-done
	log.Printf("[%s] Connection closed for client", clientID)
}

// truncateMessage shortens messages for logging to prevent overwhelming the console
func truncateMessage(msg []byte) string {
	const maxLen = 200
	if len(msg) > maxLen {
		return string(msg[:maxLen]) + "..."
	}
	return string(msg)
}
```

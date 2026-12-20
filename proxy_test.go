package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestTruncateMessage(t *testing.T) {
	shortMsg := []byte("hello mcp")
	if got := truncateMessage(shortMsg); got != "hello mcp" {
		t.Errorf("expected 'hello mcp', got '%s'", got)
	}

	longStr := strings.Repeat("a", 300)
	longMsg := []byte(longStr)
	got := truncateMessage(longMsg)
	if len(got) > 205 {
		t.Errorf("expected truncated message length around 203, got %d", len(got))
	}
	if !strings.HasSuffix(got, "...") {
		t.Errorf("expected truncated message to end with '...'")
	}
}

func TestProxyHandlerIntegration(t *testing.T) {
	// Create a mock MCP WebSocket server
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		for {
			mt, msg, err := conn.ReadMessage()
			if err != nil {
				break
			}
			// Echo back with a prefix
			err = conn.WriteMessage(mt, append([]byte("echo: "), msg...))
			if err != nil {
				break
			}
		}
	}))
	defer targetServer.Close()

	// Parse target address from mock server URL
	targetURL := strings.TrimPrefix(targetServer.URL, "http://")
	*targetAddr = targetURL
	*disconnectChance = 0.0

	// Create a proxy test server
	proxyServer := httptest.NewServer(http.HandlerFunc(proxyHandler))
	defer proxyServer.Close()

	// Connect a client websocket to the proxy server
	wsURL := "ws" + strings.TrimPrefix(proxyServer.URL, "http")
	clientConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("failed to connect to proxy: %v", err)
	}
	defer clientConn.Close()

	// Send a test message
	testMsg := []byte("ping mcp")
	err = clientConn.WriteMessage(websocket.TextMessage, testMsg)
	if err != nil {
		t.Fatalf("failed to write message to proxy: %v", err)
	}

	// Read the echoed message back
	mt, reply, err := clientConn.ReadMessage()
	if err != nil {
		t.Fatalf("failed to read response from proxy: %v", err)
	}

	if mt != websocket.TextMessage {
		t.Errorf("expected text message, got %d", mt)
	}

	expectedReply := "echo: ping mcp"
	if string(reply) != expectedReply {
		t.Errorf("expected '%s', got '%s'", expectedReply, string(reply))
	}
}

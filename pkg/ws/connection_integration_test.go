package ws

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/gorilla/websocket"
)

func TestWebSocketConnectionReceivesAndSendsFrame(t *testing.T) {
	server := ghttp.GetServer("ws-wire-" + guid.S())
	server.SetAddr("127.0.0.1:0")
	server.BindHandler("/ws", func(r *ghttp.Request) {
		socket, err := r.WebSocket()
		if err != nil {
			return
		}
		conn := NewConnection(r.GetCtx(), 42, socket, 30, 2, 2)
		message, err := conn.ReadMessage()
		if err == nil {
			_ = conn.SendMessage(message)
			_, _ = conn.ReadMessage() // Keep the socket alive until the client closes after reading the echo.
		}
		conn.Close(context.Background())
	})
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	address := server.GetListenedAddress()
	target := url.URL{Scheme: "ws", Host: address, Path: "/ws"}
	client, _, err := websocket.DefaultDialer.Dial(target.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	payload := []byte(`{"type":"PING","data":{}}`)
	if err := client.WriteMessage(websocket.TextMessage, payload); err != nil {
		t.Fatal(err)
	}
	_ = client.SetReadDeadline(time.Now().Add(3 * time.Second))
	kind, got, err := client.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	if kind != websocket.TextMessage || string(got) != string(payload) {
		t.Fatalf("received type=%d payload=%s", kind, got)
	}
}

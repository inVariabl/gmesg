package ipc

import (
	"encoding/json"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type echoHandler struct{}

func (echoHandler) Handle(_ string, params json.RawMessage) (json.RawMessage, error) {
	return params, nil
}

func startTestClient(t *testing.T) (*Server, *Client) {
	t.Helper()
	server := NewServer(filepath.Join(t.TempDir(), SocketName), echoHandler{})
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	client, err := Dial(server.socketPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	return server, client
}

func callWithTimeout(t *testing.T, client *Client, params, result any) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- client.Call("echo", params, result) }()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("IPC call did not complete")
		return nil
	}
}

func TestLargeRequestAndResponse(t *testing.T) {
	_, client := startTestClient(t)
	for _, size := range []int{128, 64 << 10, 2 << 20} {
		input := strings.Repeat("x", size)
		var output string
		if err := callWithTimeout(t, client, input, &output); err != nil {
			t.Fatalf("payload size %d: %v", size, err)
		}
		if output != input {
			t.Fatalf("payload size %d: response differs from request", size)
		}
	}
}

func TestLargeEvent(t *testing.T) {
	server, client := startTestClient(t)
	// A completed call ensures the server has registered this connection.
	if err := callWithTimeout(t, client, nil, nil); err != nil {
		t.Fatal(err)
	}
	input := strings.Repeat("x", 2<<20)
	server.Broadcast("message", input)
	select {
	case event := <-client.Events:
		var output string
		if err := json.Unmarshal(event.Data, &output); err != nil {
			t.Fatal(err)
		}
		if event.Event != "message" || output != input {
			t.Fatal("event differs from broadcast")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("event did not arrive")
	}
	if err := callWithTimeout(t, client, "after event", nil); err != nil {
		t.Fatalf("connection failed after large event: %v", err)
	}
}

func TestReadError(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	t.Cleanup(func() { serverConn.Close() })
	client := &Client{
		conn: clientConn, enc: json.NewEncoder(clientConn), dec: json.NewDecoder(clientConn),
		pending: make(map[int]chan Response), Events: make(chan Event, 1), done: make(chan struct{}),
	}
	t.Cleanup(client.Close)
	go client.readLoop()
	go func() {
		var req Request
		if json.NewDecoder(serverConn).Decode(&req) == nil {
			serverConn.Write([]byte("invalid JSON\n"))
		}
	}()
	err := callWithTimeout(t, client, nil, nil)
	var syntaxErr *json.SyntaxError
	if !errors.Is(err, ErrClosed) || !errors.As(err, &syntaxErr) {
		t.Fatalf("expected closed connection with JSON error, got %v", err)
	}
}

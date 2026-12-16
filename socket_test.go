//go:build integration

package main

import (
	"context"
	"encoding/json"
	"github.com/gorilla/websocket"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestMultiplayer(t *testing.T) {
	listener := &pipeListener{make(chan net.Conn), make(chan struct{})}
	srv := http.Server{Handler: http.HandlerFunc(socket)}
	go srv.Serve(listener)
	defer srv.Close()
	dialer := websocket.Dialer{NetDialContext: listener.dial, HandshakeTimeout: 5 * time.Second}
	connect := func() *websocket.Conn {
		c, _, err := dialer.Dial("ws://localhost:20500/ws", nil)
		if err != nil {
			t.Fatal(err)
		}
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		return c
	}
	a, b := connect(), connect()
	defer a.Close()
	defer b.Close()
	send := func(c *websocket.Conn, m cmd) {
		data, _ := json.Marshal(m)
		if err := c.WriteMessage(websocket.BinaryMessage, data); err != nil {
			t.Fatal(err)
		}
	}
	read := func(c *websocket.Conn) view {
		var v view
		typ, data, err := c.ReadMessage()
		if err != nil || typ != websocket.BinaryMessage || json.Unmarshal(data, &v) != nil {
			t.Fatal("invalid frame", err)
		}
		return v
	}
	send(b, cmd{Action: "lobby"})
	readLobby := func() []listing {
		_, data, err := b.ReadMessage()
		var v struct{ Rooms []listing }
		if err != nil || json.Unmarshal(data, &v) != nil || v.Rooms == nil {
			t.Fatal("missing lobby", err)
		}
		return v.Rooms
	}
	if len(readLobby()) != 0 {
		t.Fatal("unexpected listing")
	}
	send(a, cmd{Action: "join", Name: "A", Stake: 10, Public: true, Avatar: 4})
	listed := readLobby()
	if len(listed) != 1 || listed[0].Name != "A" || listed[0].Avatar != 4 || listed[0].Room != read(a).Room {
		t.Fatal(listed)
	}
	send(b, cmd{Action: "join", Name: "B", Room: listed[0].Room})
	read(b)
	send(a, cmd{Action: "start", Rev: read(a).Rev})
	x, y := read(a), read(b)
	if !x.Started || x.You == y.You || len(x.Hand) != 3 || len(y.Hand) != 3 {
		t.Fatal("deal")
	}
	send(a, cmd{Action: "play", Card: x.Hand[0], Rev: x.Rev})
	if len(read(a).Hand) != 2 || read(b).Table[0].Card != x.Hand[0] {
		t.Fatal("broadcast")
	}
}

// Use a real HTTP upgrade and binary frames without requiring a TCP port.
type pipeListener struct {
	connections chan net.Conn
	done        chan struct{}
}

func (p *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-p.connections:
		return c, nil
	case <-p.done:
		return nil, net.ErrClosed
	}
}
func (p *pipeListener) Close() error   { close(p.done); return nil }
func (p *pipeListener) Addr() net.Addr { return &net.TCPAddr{Port: 20500} }
func (p *pipeListener) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	client, server := net.Pipe()
	select {
	case p.connections <- server:
		return client, nil
	case <-ctx.Done():
		client.Close()
		server.Close()
		return nil, ctx.Err()
	}
}

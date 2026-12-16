package main

import (
	"encoding/json"
	"testing"
)

func TestLobbyLifecycle(t *testing.T) {
	peerForTest := func() *peer { return &peer{out: make(chan []byte, 4)} }
	watcher := peerForTest()
	spectators[watcher] = struct{}{}
	defer delete(spectators, watcher)
	read := func(n int) listing {
		t.Helper()
		var msg struct{ Rooms []listing }
		select {
		case data := <-watcher.out:
			if json.Unmarshal(data, &msg) != nil || len(msg.Rooms) != n {
				t.Fatalf("unexpected lobby %s", data)
			}
		default:
			t.Fatal("missing lobby event")
		}
		if n > 0 {
			return msg.Rooms[0]
		}
		return listing{}
	}
	private, _ := join(peerForTest(), cmd{Name: "Hidden", Stake: 10})
	defer private.leave(0)
	r, _ := join(peerForTest(), cmd{Name: "Host", Avatar: 5, Stake: 25, Public: true})
	defer delete(rooms, r.Room)
	if l := read(1); l.Name != "Host" || l.Avatar != 5 || l.Stake != 25 {
		t.Fatal(l)
	}
	for i := 1; i < 4; i++ {
		join(peerForTest(), cmd{Name: "Visitor", Room: r.Room})
		if i == 3 {
			read(0)
		} else if read(1).Players != i+1 {
			t.Fatal("seat count")
		}
	}
	r.leave(0)
	if l := read(1); l.Name != "Visitor" || l.Players != 3 {
		t.Fatal(l)
	}
	r.Started = true
	broadcastLobby()
	read(0)
	if rr, _ := join(peerForTest(), cmd{Name: "Late", Room: r.Room}); rr != nil {
		t.Fatal("late join")
	}
}

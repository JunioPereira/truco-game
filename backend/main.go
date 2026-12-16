package main

import (
	"crypto/rand"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type cmd struct {
	Public             bool
	Avatar             int
	Action, Name, Room string
	Stake, Card        int
	Rev                uint64
}
type peer struct {
	avatar int
	out    chan []byte
	name   string
}
type room struct {
	Public bool
	game
	Room        string
	Stake, Host int
	Rev         uint64
	Started     bool
	seats       [4]*peer
	timer       *time.Timer
}
type view struct {
	Public  bool
	Avatars [4]int
	game
	Room             string
	Stake, Host, You int
	Rev              uint64
	Started          bool
	Names            [4]string
	Hand             []int
	Counts           [4]int
}

func (r *room) view(i int) view {
	v := view{Public: r.Public, Avatars: [4]int{0, 1, 2, 3}, game: r.game, Room: r.Room, Stake: r.Stake, Host: r.Host, You: i, Rev: r.Rev, Started: r.Started, Hand: r.hands[i]}
	for j, p := range r.seats {
		if p != nil {
			v.Names[j] = p.name
			v.Avatars[j] = p.avatar
		}
		v.Counts[j] = len(r.hands[j])
	}
	return v
}

var mu sync.Mutex
var rooms = map[string]*room{}

func (p *peer) send(v any) {
	b, _ := json.Marshal(v)
	p.enqueue(b)
}
func (p *peer) enqueue(b []byte) {
	select {
	case p.out <- b:
	default:
		select {
		case <-p.out:
		default:
		}
		p.out <- b
	}
}
func (r *room) publish() {
	r.Rev++
	rev := r.Rev
	if r.timer != nil {
		r.timer.Stop()
	}
	for i, p := range r.seats {
		if p != nil {
			p.send(r.view(i))
		}
	}
	if !r.Started || r.Score[0] == 12 || r.Score[1] == 12 {
		return
	}
	d := 850 * time.Millisecond
	if r.Result != "" || len(r.Table) == 4 {
		d = 2100 * time.Millisecond
	} else if r.seats[r.Turn] != nil {
		d = 30 * time.Second
	}
	r.timer = time.AfterFunc(d, func() {
		mu.Lock()
		defer mu.Unlock()
		if r.Rev != rev || rooms[r.Room] != r {
			return
		}
		switch {
		case r.Result != "":
			r.deal()
		case len(r.Table) == 4:
			r.Table = nil
		default:
			r.bot()
		}
		r.publish()
	})
}
func (r *room) leave(i int) {
	if r.Public && !r.Started {
		defer broadcastLobby()
	}
	r.seats[i] = nil
	for j, p := range r.seats {
		if p != nil {
			if r.Host == i {
				r.Host = j
			}
			r.publish()
			return
		}
	}
	delete(rooms, r.Room)
	if r.timer != nil {
		r.timer.Stop()
	}
}
func join(p *peer, m cmd) (*room, int) {
	p.name = strings.TrimSpace(m.Name)
	if p.name == "" || len([]rune(p.name)) > 16 {
		return nil, -1
	}
	r := rooms[m.Room]
	if m.Room == "" && m.Stake >= 10 && m.Stake <= 100 && len(rooms) < 2000 {
		r = &room{Public: m.Public, Room: rand.Text(), Stake: m.Stake}
		rooms[r.Room] = r
	}
	if r != nil && !r.Started {
		for i, s := range r.seats {
			if s == nil {
				delete(spectators, p)
				p.avatar = m.Avatar
				if p.avatar < 0 || p.avatar >= 6 {
					p.avatar = i
				}
				r.seats[i] = p
				r.publish()
				if r.Public {
					broadcastLobby()
				}
				return r, i
			}
		}
	}
	return nil, -1
}

func allowedOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	if allowed := strings.TrimSuffix(strings.TrimSpace(os.Getenv("VIRA_FRONTEND_ORIGIN")), "/"); allowed != "" {
		return origin == allowed
	}
	return origin == "http://"+r.Host || origin == "https://"+r.Host
}

var upgrade = websocket.Upgrader{HandshakeTimeout: 5 * time.Second, CheckOrigin: allowedOrigin}

func socket(w http.ResponseWriter, q *http.Request) {
	c, e := upgrade.Upgrade(w, q, nil)
	if e != nil {
		slog.Warn("WebSocket upgrade failed", "origin_allowed", allowedOrigin(q), "error", e)
		return
	}
	p := &peer{out: make(chan []byte, 4)}
	var r *room
	var i int
	defer func() {
		mu.Lock()
		if r != nil {
			r.leave(i)
		}
		delete(spectators, p)
		close(p.out)
		mu.Unlock()
		c.Close()
	}()
	go func() {
		defer c.Close()
		tick := time.NewTicker(20 * time.Second)
		defer tick.Stop()
		for {
			select {
			case b, ok := <-p.out:
				if !ok {
					return
				}
				c.SetWriteDeadline(time.Now().Add(5 * time.Second))
				if c.WriteMessage(websocket.BinaryMessage, b) != nil {
					return
				}
			case <-tick.C:
				if c.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)) != nil {
					return
				}
			}
		}
	}()
	c.SetReadLimit(1024)
	c.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.SetPongHandler(func(string) error { return c.SetReadDeadline(time.Now().Add(60 * time.Second)) })
	for {
		t, b, err := c.ReadMessage()
		if err != nil {
			return
		}
		var m cmd
		if t != websocket.BinaryMessage || json.Unmarshal(b, &m) != nil {
			return
		}
		mu.Lock()
		if r == nil && m.Action == "lobby" {
			if _, ok := spectators[p]; !ok {
				spectators[p] = struct{}{}
				p.enqueue(lobbySnapshot())
			}
		} else if r == nil && m.Action == "join" {
			r, i = join(p, m)
			if r == nil {
				p.send(map[string]string{"Error": "Mesa indisponível. Confira o convite, o nome e a entrada."})
			}
		} else if r != nil && m.Rev == r.Rev {
			if m.Action == "start" && i == r.Host && (!r.Started || r.Score[0] == 12 || r.Score[1] == 12) {
				notify := r.Public && !r.Started
				r.Started = true
				if notify {
					broadcastLobby()
				}
				r.game = game{}
				r.deal()
				r.publish()
			} else if r.Started && r.act(i, m.Action, m.Card) {
				r.publish()
			}
		}
		mu.Unlock()
	}
}
func main() {
	router := chi.NewRouter()
	router.Get("/ws", socket)
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	staticDir := "frontend/dist/truco/browser"
	if _, err := os.Stat("go.mod"); err == nil {
		staticDir = "../frontend/dist/truco/browser"
	}
	router.Handle("/*", http.FileServer(http.Dir(staticDir)))
	addr := os.Getenv("VIRA_ADDR")
	if addr == "" {
		addr = "127.0.0.1:20500"
	}
	s := http.Server{Addr: addr, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		slog.Error("Cannot listen", "address", addr, "error", err)
		os.Exit(1)
	}
	slog.Info("VIRA listening", "address", listener.Addr())
	slog.Error("HTTP stopped", "error", s.Serve(listener))
}

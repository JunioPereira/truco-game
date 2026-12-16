package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestGames(t *testing.T) {
	for range 100 {
		var g game
		g.deal()
		if g.act(1, "play", g.hands[1][0]) || g.act(0, "play", 99) {
			t.Fatal("illegal play")
		}
		for step := 0; g.Score[0] < 12 && g.Score[1] < 12; step++ {
			if step > 2000 {
				t.Fatal("stalled")
			}
			switch {
			case g.Result != "":
				g.deal()
			case len(g.Table) == 4:
				g.Table = nil
			default:
				g.bot()
			}
		}
	}
}
func TestRules(t *testing.T) {
	g := game{}
	g.deal()
	g.Vira = 39
	if g.power(3) <= g.power(2) || g.power(0) <= g.power(39) {
		t.Fatal("manilha")
	}
	if winner([]int{-1, 0}) != 0 || winner([]int{1, 0, -1}) != 1 || winner([]int{-1, -1, -1}) != -1 {
		t.Fatal("ties")
	}
	if !g.act(0, "raise", 0) || !g.act(1, "accept", 0) || g.Value != 3 || g.Next != 0 {
		t.Fatal("accept")
	}
	g.act(0, "play", g.hands[0][0])
	if !g.act(1, "raise", 0) || g.Offer != 6 || !g.act(2, "fold", 0) || g.Score[1] != 3 {
		t.Fatal("fold")
	}
}
func TestRoom(t *testing.T) {
	newPeer := func() *peer { return &peer{out: make(chan []byte, 4)} }
	if r, _ := join(newPeer(), cmd{Name: "x", Stake: 9}); r != nil {
		t.Fatal("minimum")
	}
	r, _ := join(newPeer(), cmd{Name: "host", Stake: 10})
	defer delete(rooms, r.Room)
	for i := 1; i <= 4; i++ {
		_, seat := join(newPeer(), cmd{Name: "guest", Room: r.Room})
		if i < 4 && seat != i || i == 4 && seat != -1 {
			t.Fatal("capacity")
		}
	}
	r.deal()
	b, _ := json.Marshal(r.view(0))
	if bytes.Contains(bytes.ToLower(b), []byte("hands")) || len(r.view(0).Hand) != 3 {
		t.Fatal("private cards")
	}
	r.leave(0)
	if r.Host != 1 {
		t.Fatal("host transfer")
	}
}

func TestRaiseAfterBotLastCard(t *testing.T) {
	for caller := 0; caller < 4; caller++ {
		for _, test := range []struct {
			card   int
			accept bool
		}{{18, true}, {27, true}, {1, false}} {
			next := (caller + 1) % 4
			g := game{Score: [2]int{1, 1}, Tricks: []int{0, 1}, Turn: next, Vira: 21, Value: 1, raiser: -1}
			partner := 28
			if !test.accept {
				partner = 4
			}
			for j, c := range []int{test.card, 11, partner, 29} {
				g.hands[(next+j)%4] = []int{c}
			}
			for _, c := range []int{test.card, 11, partner} {
				if !g.act(g.Turn, "play", c) {
					t.Fatal("play")
				}
			}
			if !g.act(caller, "raise", 0) || g.Offer != 3 || len(g.hands[g.Turn]) != 0 {
				t.Fatal("setup")
			}
			g.bot()
			if g.Offer != 0 {
				t.Fatal("unanswered raise")
			}
			if test.accept {
				winningTeam := next % 2
				if test.card == 18 {
					winningTeam = 0
				} // Tied aces give the hand to the first trick winner.
				if g.Turn != caller || g.Value != 3 || !g.act(caller, "play", 29) || g.Score[winningTeam] != 4 {
					t.Fatal("accept", g)
				}
			} else if g.Score[caller%2] != 2 || g.Result == "" {
				t.Fatal("fold", g)
			}
		}
	}
}

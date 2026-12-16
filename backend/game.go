package main

import (
	"crypto/rand"
	"math/big"
	"slices"
)

type play struct {
	Seat int
	Card int
}
type game struct {
	Score                                  [2]int
	Tricks                                 []int
	Table                                  []play
	Turn, Vira, Value, Offer, Caller, Next int
	Result                                 string
	hands                                  [4][]int
	lead, first, raiser                    int
}

func (g *game) deal() {
	deck := make([]int, 40)
	for i := range deck {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			panic(err)
		}
		j := int(n.Int64())
		deck[i] = deck[j]
		deck[j] = i
	}
	*g = game{Score: g.Score, first: g.first, Turn: g.first, lead: g.first, Vira: deck[12], Value: 1, raiser: -1}
	for i := range 4 {
		g.hands[i] = deck[i*3 : i*3+3 : i*3+3]
	}
	if g.Score[0] == 11 || g.Score[1] == 11 {
		g.raiser = 2
		if g.Score[0] != g.Score[1] {
			g.Value = 3
		}
	}
	g.update()
}
func (g *game) update() {
	g.Next = 0
	if g.raiser != -1 && g.raiser != g.Turn%2 {
		return
	}
	g.Next = min(12, g.Value+3)
	if g.Value == 1 {
		g.Next = 3
	}
	if g.Value == 12 {
		g.Next = 0
	}
}
func (g *game) power(c int) int {
	if c/4 == (g.Vira/4+1)%10 {
		return 10 + c%4
	}
	return c / 4
}
func (g *game) award(team int) {
	g.Score[team] = min(12, g.Score[team]+g.Value)
	g.first = (g.first + 1) % 4
	g.Result = []string{"Azul", "Vermelho"}[team] + " ganhou a mão"
	g.Next = 0
}
func winner(t []int) int {
	for _, s := range []int{0, 1} {
		if len(t) >= 2 && ((t[0] == s && (t[1] == s || t[1] == -1)) || (t[0] == -1 && t[1] == s)) {
			return s
		}
	}
	if len(t) < 3 {
		return -2
	}
	if t[2] != -1 {
		return t[2]
	}
	return t[0]
}
func (g *game) act(seat int, action string, c int) bool {
	if seat != g.Turn || g.Result != "" || len(g.Table) == 4 {
		return false
	}
	if g.Offer > 0 {
		switch action {
		case "fold":
			g.award(g.Caller % 2)
			g.Offer = 0
		case "accept":
			g.Value = g.Offer
			g.Offer = 0
			g.raiser = seat % 2
			g.Turn = g.Caller
			g.update()
		default:
			return false
		}
		return true
	}
	if action == "raise" && g.Next > 0 {
		g.Offer = g.Next
		g.Next = 0
		g.Caller = seat
		g.Turn = (seat + 1) % 4
		return true
	}
	if action != "play" || !slices.Contains(g.hands[seat], c) {
		return false
	}
	g.hands[seat] = slices.DeleteFunc(g.hands[seat], func(x int) bool { return x == c })
	g.Table = append(g.Table, play{seat, c})
	g.Turn = (seat + 1) % 4
	if len(g.Table) == 4 {
		best, team := -1, -1
		for _, p := range g.Table {
			v := g.power(p.Card)
			if v > best {
				best = v
				team = p.Seat % 2
				g.lead = p.Seat
			} else if v == best && team != p.Seat%2 {
				team = -1
			}
		}
		if team == -1 {
			g.lead = g.Table[0].Seat
		}
		g.Tricks = append(g.Tricks, team)
		g.Turn = g.lead
		switch w := winner(g.Tricks); w {
		case -1:
			g.Result = "Mão empatada"
			g.first = (g.first + 1) % 4
		case 0, 1:
			g.award(w)
		}
	}
	g.update()
	return true
}
func (g *game) bot() {
	h := g.hands[g.Turn]
	if len(h) == 0 {
		// A player can answer a raise after playing their last card.
		if g.Offer > 0 {
			best, opponent := -1, -1
			for _, p := range g.Table {
				if p.Seat%2 == g.Turn%2 {
					best = max(best, g.power(p.Card))
				} else {
					opponent = max(opponent, g.power(p.Card))
				}
			}
			if best >= 6 && best >= opponent {
				g.act(g.Turn, "accept", 0)
			} else {
				g.act(g.Turn, "fold", 0)
			}
		}
		return
	}
	high, low := h[0], h[0]
	for _, c := range h {
		if g.power(c) > g.power(high) {
			high = c
		}
		if g.power(c) < g.power(low) {
			low = c
		}
	}
	if g.Offer > 0 {
		if g.power(high) >= 6 {
			g.act(g.Turn, "accept", 0)
		} else {
			g.act(g.Turn, "fold", 0)
		}
		return
	}
	if g.Next > 0 && g.Value == 1 && g.power(high) >= 11 {
		g.act(g.Turn, "raise", 0)
		return
	}
	for _, p := range g.Table {
		if g.power(p.Card) > g.power(high) {
			high = low
			break
		}
	}
	g.act(g.Turn, "play", high)
}

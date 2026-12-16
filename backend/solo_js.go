//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"
)

func main() {
	var g game
	js.Global().Set("viraMove", js.FuncOf(func(_ js.Value, a []js.Value) any {
		switch action := a[0].String(); action {
		case "start":
			g = game{}
			g.deal()
		case "tick":
			if g.Score[0] < 12 && g.Score[1] < 12 {
				switch {
				case g.Result != "":
					g.deal()
				case len(g.Table) == 4:
					g.Table = nil
				default:
					g.bot()
				}
			}
		default:
			g.act(0, action, a[1].Int())
		}
		var counts [4]int
		for i, h := range g.hands {
			counts[i] = len(h)
		}
		b, _ := json.Marshal(struct {
			game
			Hand   []int
			Counts [4]int
		}{g, g.hands[0], counts})
		return string(b)
	}))
	select {}
}

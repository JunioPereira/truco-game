package main

import (
	"encoding/json"
	"sort"
)

// Access is serialized with seat changes under mu.
var spectators = map[*peer]struct{}{}

type listing struct {
	Room, Name             string
	Stake, Players, Avatar int
}

func lobbySnapshot() []byte {
	entries := make([]listing, 0)
	for _, r := range rooms {
		if !r.Public || r.Started {
			continue
		}
		n := 0
		for _, p := range r.seats {
			if p != nil {
				n++
			}
		}
		if n == 0 || n == 4 {
			continue
		}
		host := r.seats[r.Host]
		entries = append(entries, listing{r.Room, host.name, r.Stake, n, host.avatar})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Players != entries[j].Players {
			return entries[i].Players > entries[j].Players
		}
		return entries[i].Room < entries[j].Room
	})
	b, _ := json.Marshal(struct{ Rooms []listing }{entries})
	return b
}

func broadcastLobby() {
	if len(spectators) == 0 {
		return
	}
	data := lobbySnapshot()
	for p := range spectators {
		p.enqueue(data)
	}
}

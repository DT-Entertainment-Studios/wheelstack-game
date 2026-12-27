package server

import (
	"encoding/json"
	"slices"
	"sync"
	"wheelstack/internal/game"
)

type room struct {
	code, mode string
	players    [2]string
	round      *game.Round
	closed     bool
}

type peer struct {
	out  chan []byte
	done chan int
	once sync.Once
}

func (p *peer) stop(code int) { p.once.Do(func() { p.done <- code }) }

// Freeze snapshots before unlocking. Slow readers reconnect rather than miss updates.
func (p *peer) send(v any) {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	select {
	case p.out <- data:
	default:
		p.stop(retryLater)
	}
}

type store struct {
	sync.Mutex
	rooms, members map[string]*room
	invites        map[string]Invitation
	presence, play map[string]*peer
}

func newStore() *store {
	return &store{
		rooms: map[string]*room{}, members: map[string]*room{},
		invites:  map[string]Invitation{},
		presence: map[string]*peer{}, play: map[string]*peer{},
	}
}

func (s *store) connected(r *room) [2]bool {
	var c [2]bool
	for i, u := range r.players {
		c[i] = s.members[u] == r && s.play[u] != nil
	}
	if r.code == "local" {
		c[1] = c[0]
	}
	return c
}

func (s *store) publish(r *room) {
	c := s.connected(r)
	players := r.players
	if r.code == "local" {
		players[1] = "Gast"
	}
	for i, u := range r.players {
		if u != "" && c[i] {
			s.play[u].send(Snapshot{r.code, r.mode, players, c, i + 1, r.closed, r.round})
		}
	}
}

func (s *store) broadcast() {
	free := []string{}
	for u := range s.presence {
		if s.members[u] == nil {
			free = append(free, u)
		}
	}
	slices.Sort(free)
	for u, p := range s.presence {
		v := Presence{User: u, Free: free, Inbox: []Invitation{}, Sent: []Invitation{}}
		if r := s.members[u]; r != nil {
			v.Code = r.code
		}
		for _, inv := range s.invites {
			if inv.To == u {
				v.Inbox = append(v.Inbox, inv)
			}
			if inv.From == u {
				v.Sent = append(v.Sent, inv)
			}
		}
		p.send(v)
	}
}

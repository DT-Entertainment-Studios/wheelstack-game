package server

import (
	"sync"
	"testing"
)

func TestBacklogIsRetryable(t *testing.T) {
	p := &peer{out: make(chan []byte, 1), done: make(chan int, 1)}
	p.send(Presence{})
	p.send(Presence{})
	p.stop(sessionEnded)
	if code := <-p.done; code != 1013 {
		t.Fatalf("overflow closed with %d, want retryable 1013", code)
	}
}

func TestConcurrentSeats(t *testing.T) {
	s := newStore()
	code, _ := s.action("A", "create", Action{Mode: "four"})
	a := Action{Code: code}
	var wg sync.WaitGroup
	for _, u := range []string{"B", "C"} {
		wg.Go(func() { s.action(u, "join", a) })
	}
	wg.Wait()
	r := s.rooms[code]
	if len(s.members) != 2 || r.players[1] == "" || s.act("A", "start", a) == "" {
		t.Fatal(r)
	}
	next := r.players[1]
	s.action("A", "leave", a)
	if r.players[0] != next || r.players[1] != "" {
		t.Fatal(r)
	}
	s.action(next, "leave", a)
	if len(s.rooms) > 0 {
		t.Fatal(s.rooms)
	}
}

func TestInvitations(t *testing.T) {
	s := newStore()
	s.presence["B"] = &peer{}
	s.presence["C"] = &peer{}
	s.act("A", "create", Action{Mode: "four"})
	code := s.members["A"].code
	for _, v := range []string{"B", "B", "C"} {
		s.act("A", "invite", Action{Code: code, User: v})
	}
	if len(s.invites) != 2 {
		t.Fatal(s.invites)
	}
	var id string
	for _, i := range s.invites {
		if i.To == "B" {
			id = i.ID
		}
	}
	s.join("C", code)
	if len(s.invites) != 0 || s.act("B", "accept", Action{Invite: id}) == "" {
		t.Fatal(s.invites)
	}
}

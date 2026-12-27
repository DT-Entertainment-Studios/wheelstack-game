package server

import (
	"crypto/rand"
	"math/big"
	"strings"
	"wheelstack/internal/game"
)

const missing = "Dieses Spiel ist nicht mehr verfügbar."
const invalid = "Diese Aktion ist nicht möglich."

func (s *store) code() string {
	for {
		var b [6]byte
		for i := range b {
			n, err := rand.Int(rand.Reader, big.NewInt(26))
			if err != nil {
				panic(err)
			}
			b[i] = 'A' + byte(n.Int64())
		}
		if s.rooms[string(b[:])] == nil {
			return string(b[:])
		}
	}
}

func (s *store) join(u, code string) string {
	if r := s.members[u]; r != nil {
		if r.code == code {
			return ""
		}
		return "Du bist bereits in einem Spiel."
	}
	r := s.rooms[code]
	if r == nil {
		return missing
	}
	if r.players[1] != "" || r.round != nil {
		return "Dieser Raum ist bereits belegt."
	}
	r.players[1] = u
	s.members[u] = r
	s.clear(u, code)
	return ""
}

func (s *store) leave(u string, r *room) string {
	if r.round != nil && r.round.Result == nil {
		return "Gib zuerst die Runde auf."
	}
	delete(s.members, u)
	if p := s.play[u]; p != nil {
		delete(s.play, u)
		p.stop(sessionEnded)
	}
	if r.round != nil {
		r.closed = true
		r.round.Pending = nil
		for _, v := range r.players {
			if s.members[v] == r {
				return ""
			}
		}
	} else {
		if r.players[0] == u {
			r.players[0] = r.players[1]
		}
		r.players[1] = ""
		if r.players[0] != "" {
			return ""
		}
	}
	delete(s.rooms, r.code)
	s.clear(u, r.code)
	return ""
}

func (s *store) act(u, kind string, a Action) string {
	a.Code = strings.ToUpper(strings.TrimSpace(a.Code))
	if a.Code == "LOCAL" {
		a.Code = "local"
	}
	r := s.members[u]
	validMode := a.Mode == "four" || a.Mode == "full"
	switch kind {
	case "local", "create":
		if r != nil || !validMode {
			return invalid
		}
		r = &room{code: "local", mode: a.Mode, players: [2]string{u, ""}}
		if kind == "local" {
			r.round = game.New(a.Mode == "full", true)
		} else {
			r.code = s.code()
			s.rooms[r.code] = r
		}
		s.members[u] = r
		s.clear(u, "")
		return ""
	case "join":
		return s.join(u, a.Code)
	case "accept", "decline", "cancel", "invite":
		return s.invite(u, kind, a)
	}
	if r == nil || r.code != a.Code {
		return missing
	}
	if kind == "leave" {
		return s.leave(u, r)
	}
	if r.players[0] != u || r.round != nil {
		return invalid
	}
	if kind == "mode" && validMode {
		r.mode = a.Mode
		return ""
	}
	if kind == "start" && s.connected(r) == [2]bool{true, true} {
		r.round = game.New(r.mode == "full", false)
		s.clear("", r.code)
		return ""
	}
	return invalid
}

func (s *store) action(u, kind string, a Action) (string, string) {
	s.Lock()
	defer s.Unlock()
	old := s.members[u]
	if err := s.act(u, kind, a); err != "" {
		return "", err
	}
	code := ""
	if r := s.members[u]; r != nil {
		code = r.code
		s.publish(r)
	} else if old != nil {
		s.publish(old)
	}
	s.broadcast()
	return code, ""
}

package server

import "crypto/rand"

func (s *store) clear(u, code string) {
	for id, i := range s.invites {
		if i.To == u || i.Code == code {
			delete(s.invites, id)
		}
	}
}

func (s *store) invite(u, kind string, a Action) string {
	if kind == "invite" {
		r := s.members[u]
		if r == nil || r.code != a.Code || r.round != nil || r.players[1] != "" ||
			s.presence[a.User] == nil || s.members[a.User] != nil {
			return "Diese Person ist nicht verfügbar."
		}
		for _, i := range s.invites {
			if i.Code == r.code && i.To == a.User {
				return ""
			}
		}
		id := rand.Text()
		s.invites[id] = Invitation{id, r.code, u, a.User}
		return ""
	}
	i, ok := s.invites[a.Invite]
	if ok {
		if kind == "accept" && i.To == u {
			return s.join(u, i.Code)
		}
		if kind == "cancel" && i.From == u || kind == "decline" && i.To == u {
			delete(s.invites, i.ID)
			return ""
		}
	}
	return "Diese Einladung ist nicht mehr gültig."
}

package game

import "crypto/rand"

type Request struct {
	ID            string
	Player, Index int
}

func (r *Round) ask(p int) bool {
	if r.Pending != nil || (r.Result != nil && r.Result.Resigned) {
		return false
	}
	for i := len(r.Moves) - 1; i >= 0; i-- {
		m := &r.Moves[i]
		if m.Player != p {
			continue
		}
		if m.Used {
			return false
		}
		m.Used = true
		r.Pending = &Request{rand.Text(), p, i}
		return true
	}
	return false
}

func (r *Round) decide(kind string, p int, id string) bool {
	q := r.Pending
	if q == nil || q.ID != id {
		return false
	}
	switch kind {
	case "cancel":
		if q.Player != p {
			return false
		}
	case "approve", "reject":
		if q.Player == p {
			return false
		}
		if kind == "approve" {
			for _, m := range r.Moves[q.Index:] {
				r.Board[m.Y][m.X] = 0
			}
			r.Moves = r.Moves[:q.Index]
			r.Turn = q.Player
			r.Lines, r.Scores = r.Board.scan()
			r.Result = nil
			r.Votes = [2]bool{}
		}
	default:
		return false
	}
	r.Pending = nil
	return true
}

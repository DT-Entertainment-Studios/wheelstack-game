package game

import "crypto/rand"

type Move struct {
	Cell
	Player int
	Used   bool
}

type Result struct {
	Winner   int
	Resigned bool
}

type Round struct {
	ID          string
	Board       Board
	Turn        int
	Scores      [2]int
	Lines       []Line
	Moves       []Move
	Result      *Result
	Votes       [2]bool
	Pending     *Request
	full, local bool
}

func New(full, local bool) *Round {
	var b [1]byte
	rand.Read(b[:])
	return &Round{ID: rand.Text(), Turn: 1 + int(b[0]&1), full: full, local: local}
}

func (r *Round) drop(p, column int) bool {
	if r.Result != nil || r.Pending != nil || r.Turn != p || column < 1 || column > Width {
		return false
	}
	x := column - 1
	for y := range Height {
		if r.Board[y][x] != 0 {
			continue
		}
		r.Board[y][x] = p
		r.Moves = append(r.Moves, Move{Player: p, Cell: Cell{x, y}})
		r.Lines, r.Scores = r.Board.scan()
		r.Turn = 3 - p
		if !r.full && len(r.Lines) > 0 {
			r.Result = &Result{Winner: p}
		} else if len(r.Moves) == Width*Height {
			r.Result = &Result{}
			if r.Scores[0] > r.Scores[1] {
				r.Result.Winner = 1
			} else if r.Scores[1] > r.Scores[0] {
				r.Result.Winner = 2
			}
		}
		return true
	}
	return false
}

// Apply assumes the caller has bound the seat and round ID to the live socket.
func (r *Round) Apply(kind string, p, column int, request string, connected bool) bool {
	if p != 1 && p != 2 {
		return false
	}
	switch kind {
	case "drop":
		return connected && r.drop(p, column)
	case "resign":
		if r.Result != nil {
			return false
		}
		r.Result = &Result{Winner: 3 - p, Resigned: true}
		r.Pending = nil
		return true
	case "replay":
		if r.Result == nil || r.Pending != nil || !connected || r.Votes[p-1] {
			return false
		}
		r.Votes[p-1] = true
		if r.local || r.Votes[2-p] {
			next := New(r.full, r.local)
			if r.Result.Winner != 0 {
				next.Turn = 3 - r.Result.Winner
			}
			*r = *next
		}
		return true
	case "ask":
		return r.ask(p)
	default:
		return r.decide(kind, p, request)
	}
}

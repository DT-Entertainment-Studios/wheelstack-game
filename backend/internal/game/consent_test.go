package game

import "testing"

func TestRollback(t *testing.T) {
	r := play(t, false, "1727374")
	if r.Result.Winner != 1 || !r.Apply("replay", 1, 0, "", true) || !r.ask(2) {
		t.Fatal(r)
	}
	id := r.Pending.ID
	if r.decide("approve", 2, id) || r.decide("approve", 1, "old") || r.Apply("replay", 2, 0, "", true) || !r.decide("approve", 1, id) {
		t.Fatal(r)
	}
	if r.Result != nil || len(r.Lines) != 0 || len(r.Moves) != 5 || r.Votes[0] || r.Turn != 2 || r.Apply("drop", 2, 3, "", false) {
		t.Fatal(r)
	}
}

func TestLocal(t *testing.T) {
	r := play(t, false, "3")
	r.local = true
	if !r.ask(1) || r.Pending == nil {
		t.Fatal("expected a pending request")
	}
	q := *r.Pending
	board := r.Board
	if r.drop(2, 2) || r.decide("approve", 1, q.ID) || r.decide("reject", 1, q.ID) ||
		r.decide("cancel", 2, q.ID) || r.decide("approve", 2, "stale") || r.decide("unknown", 1, q.ID) {
		t.Fatal("accepted an invalid action during a request")
	}
	if r.Pending == nil || *r.Pending != q || r.Board != board || r.Turn != 2 {
		t.Fatal("invalid action changed the pending game")
	}
	if !r.decide("approve", 2, q.ID) || r.Pending != nil || r.Board != (Board{}) || len(r.Moves) != 0 || r.Turn != 1 {
		t.Fatal("approval before a reply should remove the requested drop")
	}

	if !r.drop(1, 3) || !r.ask(1) || !r.decide("cancel", 1, r.Pending.ID) ||
		r.Pending != nil || r.Board != board || r.Turn != 2 || r.ask(1) {
		t.Fatal("withdrawal should keep the drop and consume its request")
	}
	if !r.drop(2, 2) || !r.drop(1, 1) || !r.ask(2) || !r.decide("approve", 1, r.Pending.ID) ||
		r.Pending != nil || r.Board != board || len(r.Moves) != 1 || r.Turn != 2 || r.ask(1) {
		t.Fatal("approval after a reply should remove both drops without restoring earlier eligibility")
	}
	if !r.drop(2, 2) || !r.ask(2) {
		t.Fatal("a new drop should have its own request")
	}
	board = r.Board
	if !r.decide("reject", 1, r.Pending.ID) || r.Pending != nil || r.Board != board || r.Turn != 1 || r.ask(2) {
		t.Fatal("rejection should keep the drop and consume its request")
	}
}

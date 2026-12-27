package game

import (
	"encoding/json"
	"testing"
)

func play(t *testing.T, full bool, cols string) *Round {
	t.Helper()
	r := New(full, false)
	r.Turn = 1
	for i, c := range cols {
		if !r.Apply("drop", r.Turn, int(c-'0'), "", true) {
			t.Fatal(i, r)
		}
	}
	return r
}

func TestDrops(t *testing.T) {
	r := play(t, false, "222222")
	before, _ := json.Marshal(r)
	for _, a := range [][2]int{{1, 2}, {1, 8}, {1, 0}, {2, 3}} {
		if r.drop(a[0], a[1]) {
			t.Fatal(a)
		}
	}
	after, _ := json.Marshal(r)
	if string(before) != string(after) {
		t.Fatal(r)
	}
	r = play(t, true, "172737465")
	if r.Result != nil || r.Scores != [2]int{1, 0} || r.Lines[0].End.X != 4 {
		t.Fatal(r)
	}
}

const filled = "111111222222333333444444555555666666777777"

func TestFull(t *testing.T) {
	r := play(t, true, filled)
	if r.Result.Winner != 0 || r.Scores != [2]int{3, 3} {
		t.Fatal(r)
	}
	r.ask(2)
	r.decide("approve", 1, r.Pending.ID)
	if r.Result != nil || r.Scores != [2]int{3, 3} || r.Turn != 2 {
		t.Fatal(r)
	}
}

func TestLastDrop(t *testing.T) {
	for seq, winner := range map[string]int{"633344221144314735134672255112276766776555": 0, "173357612312623312231765265564567775414444": 2} {
		if r := play(t, false, seq); r.Result.Winner != winner {
			t.Fatal(r)
		}
	}
}

func TestDrawReplay(t *testing.T) {
	r := play(t, true, filled)
	id := r.ID
	if !r.Apply("replay", 1, 0, "", true) || r.Result == nil || !r.Apply("replay", 2, 0, "", true) || r.ID == id || !r.full || len(r.Moves) != 0 || r.Turn < 1 || r.Turn > 2 || r.Scores != [2]int{} {
		t.Fatal(r)
	}
}

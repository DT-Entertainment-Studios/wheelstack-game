package game

import "testing"

func TestCross(t *testing.T) {
	var b Board
	for i := range 5 {
		b[2][i] = 1
		b[i][2] = 1
		b[i][i] = 1
		b[4-i][i] = 1
	}
	lines, s := b.scan()
	if len(lines) != 4 || s != [2]int{4, 0} {
		t.Fatal(lines, s)
	}
}

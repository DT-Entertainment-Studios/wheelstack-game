package game

const Width, Height = 7, 6

type Cell struct{ X, Y int }

type Line struct{ Start, End Cell }

// Y=0 is the bottom shelf. Columns in the protocol, unlike cells, start at 1.
type Board [Height][Width]int

func (b *Board) at(x, y int) int {
	if x < 0 || y < 0 || x >= Width || y >= Height {
		return 0
	}
	return b[y][x]
}

func (b *Board) scan() (lines []Line, scores [2]int) {
	for y, row := range b {
		for x, p := range row {
			if p == 0 {
				continue
			}
			for _, d := range []Cell{{1, 0}, {0, 1}, {1, 1}, {1, -1}} {
				if b.at(x-d.X, y-d.Y) == p {
					continue
				}
				n := 1
				for b.at(x+n*d.X, y+n*d.Y) == p {
					n++
				}
				if n >= 4 {
					scores[p-1]++
					lines = append(lines, Line{Cell{x, y}, Cell{x + (n-1)*d.X, y + (n-1)*d.Y}})
				}
			}
		}
	}
	return
}

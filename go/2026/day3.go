package _2026

import (
	. "advent/data_structures/coord"
	"advent/data_structures/matrix"
	"advent/data_structures/set"
	"advent/utils"
	"fmt"
	"strings"
)

const TREE = '#'

type Square struct {
	x_min int
	x_max int
	y_min int
	y_max int
}

func Day3Part1(input string) string {
	forest := matrix.FromString(strings.TrimSpace(input), ".")
	squares := count_squares(forest)
	return fmt.Sprint(squares)
}

func Day3Part2(input string) string {
	return ""
}

func count_squares(forest matrix.Matrix) int {
	squares := get_unique_squares(forest)
	count := 0
	for square := range squares {
		if is_square_valid(forest, square) {
			count++
		}
	}
	return count
}

// Consider every coord in the forest vs every other coord. Build a square with
// the two coords as diagonal corners. Keep only the unique ones.
func get_unique_squares(forest matrix.Matrix) set.Set[Square] {
	out := set.Set[Square]{}
	for coord := range forest {
		for other_coord := range forest {
			x1, y1 := coord.Unpack()
			x2, y2 := other_coord.Unpack()
			// ignore 0-area squares
			if x1 == x2 || y1 == y2 {
				continue
			}
			dx := utils.AbsInt(x1 - x2)
			dy := utils.AbsInt(y1 - y2)
			// Ignore non-squares!!!
			if dx != dy {
				continue
			}
			out.Add(build_square(coord, other_coord))
		}
	}
	return out
}

// Store the x/y min/max so that Squares de-duplicate when added to a Set
func build_square(a, b Coord) Square {
	x1, y1 := a.Unpack()
	x2, y2 := b.Unpack()
	square := Square{}
	if x1 < x2 {
		square.x_min = x1
		square.x_max = x2
	} else {
		square.x_max = x1
		square.x_min = x2
	}
	if y1 < y2 {
		square.y_min = y1
		square.y_max = y2
	} else {
		square.y_max = y1
		square.y_min = y2
	}
	return square
}

// Return true if all the corners are trees
func is_square_valid(forest matrix.Matrix, square Square) bool {
	for _, x := range []int{square.x_min, square.x_max} {
		for _, y := range []int{square.y_min, square.y_max} {
			corner := Coord{x, y}
			value := forest[corner]
			if value != TREE {
				return false
			}
		}
	}
	return true
}

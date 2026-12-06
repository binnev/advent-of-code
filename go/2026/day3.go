package _2026

import (
	. "advent/data_structures/coord"
	"advent/data_structures/matrix"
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
	// NOTE: no trim!! We need the '.'s to detect the rotated squares
	forest := matrix.FromString(strings.TrimSpace(input), "")
	squares := count_rotated_squares(forest)
	return fmt.Sprint(squares)
}

func count_squares(forest matrix.Matrix) int {
	squares := get_unique_squares(forest)
	count := 0
	for _, square := range squares {
		if is_square_valid(forest, square) {
			count++
		}
	}
	return count
}

func count_rotated_squares(forest matrix.Matrix) int {
	squares := get_unique_squares(forest)
	count := 0
	for _, square := range squares {
		count += count_valid_rotated_squares(forest, square)
	}
	return count
}

// Consider every coord in the forest vs every other coord. Build a square with
// the two coords as diagonal corners. Keep only the unique ones.
func get_unique_squares(forest matrix.Matrix) []Square {
	out := make([]Square, calculate_n_squares(forest))
	_, x_max := forest.Xlim()
	_, y_max := forest.Ylim()
	var x1, x2, y1, y2 int

	for x1 = range x_max {
		for x2 = x1 + 1; x2 <= x_max; x2++ {
			for y1 = range y_max {
				for y2 = y1 + 1; y2 <= y_max; y2++ {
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
					out = append(out, (build_square(Coord{x1, y1}, Coord{x2, y2})))
				}
			}
		}
	}
	return out
}

// Calculate how many squares we will find. Can be used to preallocate memory.
func calculate_n_squares(forest matrix.Matrix) int {
	_, x_max := forest.Xlim()
	_, y_max := forest.Ylim()
	size := 1  // The size of square we're looking for
	count := 0 // Total number of squares found
	n_x := 0   // Number of `size` size squares found in the x-direction
	n_y := 0   // Number of `size` size squares found in the y-direction
	for size <= x_max && size <= y_max {
		n_x = (x_max - size + 1)
		n_y = (y_max - size + 1)
		count += n_x * n_y
		size++
	}
	return count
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

// Also consider rotated squares. What I'm going to do here is walk along all
// the edges simultaneously (clockwise). A square is a valid rotated square if
// the points equidistant along each edge are all trees:
//
// .#...
// ....#
// .....
// #....
// ...#.
//
// (each tree is 1 step along the edge clockwise)
func count_valid_rotated_squares(forest matrix.Matrix, square Square) int {
	count := 0

	// Remembering that y is positive down...
	top_cursor := Coord{square.x_min, square.y_min}    // starts at top-left
	bottom_cursor := Coord{square.x_max, square.y_max} // starts at bottom-right
	left_cursor := Coord{square.x_min, square.y_max}   // starts at bottom left
	right_cursor := Coord{square.x_max, square.y_min}  // starts at top right

	dx := square.x_max - square.x_min
	for range dx {
		display := matrix.Matrix{}
		display[top_cursor] = 'o'
		display[bottom_cursor] = 'o'
		display[right_cursor] = 'o'
		display[left_cursor] = 'o'

		// Do the check before moving the cursors, so we can detect straight
		// squares too
		hit := forest[top_cursor] == TREE && forest[bottom_cursor] == TREE && forest[left_cursor] == TREE && forest[right_cursor] == TREE
		if hit {
			count++
		}

		top_cursor[0]++
		bottom_cursor[0]--
		left_cursor[1]--
		right_cursor[1]++
	}
	return count
}

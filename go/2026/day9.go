package _2026

import (
	"advent/data_structures/matrix"
	"advent/data_structures/set"
	"fmt"
	"maps"
	"strings"
)

func Day9Part1(input string) string {
	board := matrix.FromString(input, "")
	board = deduce_damaged_traces(board)
	time := get_print_time(board)
	return fmt.Sprint(time)
}
func Day9Part2(input string) string {
	return ""
}

const EAST = "EAST"
const WEST = "WEST"
const SOUTH = "SOUTH"
const NORTH = "NORTH"

func deduce_damaged_traces(board matrix.Matrix) matrix.Matrix {

	for {
		changed := false

		for coord, trace := range board {
			// Only interested in modifying the damaged traces
			if trace != '.' {
				continue
			}

			// map of neighbour direction to value
			neighbours := map[string]rune{}

			// east, west, south, north
			for n, neighbour := range coord.CardinalNeighbours() {
				val, present := board[neighbour]
				if !present || val == '#' {
					continue
				}
				key := []string{EAST, WEST, SOUTH, NORTH}[n]
				neighbours[key] = val
			}

			dir1, dir2 := get_connected_directions(neighbours)
			if dir1 != "" && dir2 != "" {
				trace = get_trace_from_directions(dir1, dir2)
				changed = true
				board[coord] = trace
			}

		}

		if !changed {
			break
		}
	}
	return board
}

func get_print_time(board matrix.Matrix) int {
	time := 0
	for coord, trace := range board {
		trace_time := 0
		switch trace {
		case '|':
			trace_time += 2
		case '-':
			trace_time += 3
		case 'F':
			trace_time += 5
		case '7':
			trace_time += 7
		case 'L':
			trace_time += 11
		case 'J':
			trace_time += 13
		default:
			continue
		}
		x, y := coord.Unpack()
		trace_time *= 1 + y + x*1000
		time += trace_time
	}
	return time
}

// Given the direction of 2 neighbours, get the matching trace tile that
// connects them. NOTE: neighbours are generated in this order:
// east, west, south, north
func get_trace_from_directions(dir1, dir2 string) rune {
	directions := set.FromSlice([]string{dir1, dir2})
	if maps.Equal(directions, set.FromSlice([]string{"EAST", "WEST"})) {
		return '-'
	}
	if maps.Equal(directions, set.FromSlice([]string{"EAST", "SOUTH"})) {
		return 'F'
	}
	if maps.Equal(directions, set.FromSlice([]string{"EAST", "NORTH"})) {
		return 'L'
	}
	if maps.Equal(directions, set.FromSlice([]string{"NORTH", "SOUTH"})) {
		return '|'
	}
	if maps.Equal(directions, set.FromSlice([]string{"NORTH", "WEST"})) {
		return 'J'
	}
	if maps.Equal(directions, set.FromSlice([]string{"SOUTH", "WEST"})) {
		return '7'
	}
	panic("Unreachable!")
}

// Check if `from` can connect to `to`. `direction` is the direction from `from`
// to `to`. So if direction = EAST, then `to` is due east of `from`.
func can_connect(direction string, from, to rune) bool {
	switch direction {
	case EAST:
		if strings.Contains("FL-.", string(from)) &&
			strings.Contains("J7-.", string(to)) {
			return true
		}
	case WEST:
		if strings.Contains("J7-.", string(from)) &&
			strings.Contains("FL-.", string(to)) {
			return true
		}
	case NORTH:
		if strings.Contains("LJ|.", string(from)) &&
			strings.Contains("7F|.", string(to)) {
			return true
		}
	case SOUTH:
		if strings.Contains("7F|.", string(from)) &&
			strings.Contains("LJ|.", string(to)) {
			return true
		}
	}
	return false
}
func must_connect(direction string, neighbour rune) bool {
	neighbour_string := string(neighbour)
	if (direction == EAST && strings.Contains("J7-", neighbour_string)) ||
		(direction == WEST && strings.Contains("FL-", neighbour_string)) ||
		(direction == NORTH && strings.Contains("7F|", neighbour_string)) ||
		(direction == SOUTH && strings.Contains("LJ|", neighbour_string)) {
		return true
	}
	return false
}

// Given neighbours and their directions, return the two directions the present
// trace must connect to, if it is possible to deduce it. Else return nil
// values.
func get_connected_directions(neighbours map[string]rune) (string, string) {
	must := []string{}
	can := []string{}
	for direction, neighbour := range neighbours {
		if neighbour == '.' {
			can = append(can, direction)
		}
		if must_connect(direction, neighbour) {
			must = append(must, direction)
		}
	}
	if len(must) == 2 {
		return must[0], must[1]
	}
	if len(must) == 1 && len(can) == 1 {
		return must[0], can[0]
	}
	if len(must) == 0 && len(can) == 2 {
		return can[0], can[1]
	}
	return "", ""
}

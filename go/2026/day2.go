package _2026

import (
	"advent/utils"
	"fmt"
	"strings"
)

const sequence = "roygbv"

func Day2Part1(input string) string {
	pos := 'r'
	dist := 0
	for _, to := range input {
		dist += get_distance(pos, to, sequence)
		pos = to
	}
	return fmt.Sprint(dist)
}

func Day2Part2(input string) string {
	pos := 'r'
	sorted := sort_program(input, sequence)
	dist := 0
	for _, to := range sorted {
		dist += get_distance(pos, to, sequence)
		pos = to
	}
	return fmt.Sprint(dist)
}

func get_distance(
	from, to rune,
	sequence string,
) int {
	idx_from := strings.Index(sequence, string(from))
	idx_to := strings.Index(sequence, string(to))

	if idx_from < idx_to {
		return idx_to - idx_from
	} else if idx_from == idx_to {
		// Because we always go to the _next_ instance of the character
		return len(sequence)
	} else {
		// Wrap around to the start
		to_end := len(sequence) - idx_from
		return to_end + idx_to
	}
}

// Sort the program such that it will produce the max distance. Because the
// robot always starts on an 'r', we should be able to simply sort the
// characters in the program by their proximity to 'r'. 'r's are best, so they
// come first, then v, then b, etc.
func sort_program(program, path string) string {
	chars := utils.Map(
		func(s string) rune { return rune(s[0]) },
		strings.Split(program, ""),
	)
	chars = utils.SortBy(
		chars,
		func(c rune) int { return -get_distance('r', c, path) },
	)
	return string(chars)
}

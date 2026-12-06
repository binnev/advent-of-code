package _2026

import (
	"fmt"
	"strings"
)

func Day2Part1(input string) string {
	pos := 'r'
	s := "roygbv"
	dist := 0
	for _, to := range input {
		d := get_distance(pos, to, s)
		dist += d
		pos = to
	}
	return fmt.Sprint(dist)
}

func Day2Part2(input string) string {
	return ""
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
		return len(sequence)
	} else {
		to_end := len(sequence) - idx_from
		return to_end + idx_to
	}
}

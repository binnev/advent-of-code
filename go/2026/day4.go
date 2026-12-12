package _2026

import (
	"advent/utils"
	"fmt"
	"slices"
	"strings"
)

func Day4Part1(input string) string {
	lines := slices.Collect(strings.Lines(input))
	scores := make([]int, len(lines))
	for i, line := range lines {
		pattern := find_shortest_pattern(strings.TrimSpace(line))
		scores[i] = len(pattern)
	}
	prod := utils.Sum(scores)
	return fmt.Sprint(prod)
}

func Day4Part2(input string) string {
	parts := strings.Split(input, "\n")
	input = strings.Join(parts, "")
	return Day4Part1(input)
}

// Consider increasingly long substrings starting from the start of the string.
// Treat each one as a potential repeating pattern. Tile the pattern and compare
// against the rest of the string. If it matches, return the pattern.
func find_shortest_pattern(s string) string {
	for i := 1; i < len(s); i++ {
		pattern := s[:i]
		resolved_pattern := does_pattern_match([]byte(pattern), []byte(s))
		if resolved_pattern != "" {
			return resolved_pattern
		}
	}
	return s
}

// Compare like this. Iterate over the pattern characters and the next
// characters in the string. If the string char == pattern char, continue.
//
// If the pattern char is "?" but the string char is not, the string char
// _replaces_ the pattern char. That's because a "?" in the pattern can only
// match one concrete value.
//
// If the string char is "?", continue. Any pattern char will match this
func does_pattern_match(pattern, s []byte) string {
	for i, char := range s {
		pattern_i := i % len(pattern)
		pattern_char := pattern[pattern_i]
		if char == '?' {
			// If the string char is a wildcard, any pattern char will match it
			continue
		} else if pattern_char == '?' {
			// char replaces pattern char, so the pattern char can only match
			// one concrete character
			pattern[pattern_i] = char
		} else if pattern_char == char {
			// non-wildcard match
			continue
		} else {
			// non-match, even after all the wildcard logic. The pattern does
			// not match s
			return ""
		}
	}
	// Return the pattern with resolved wildcards
	return string(pattern)
}

func join_lines(input string) string {
	return strings.ReplaceAll(input, "\n", "")
}

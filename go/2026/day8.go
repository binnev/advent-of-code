package _2026

import (
	"advent/utils"
	"slices"
	"strings"
)

func Day8Part1(input string) string {
	seed, start, pw_len := parse_day8(input)
	start-- // puzzle is 1-based, I index 0-based
	target_len := start + pw_len
	extended := extend(seed, target_len)
	password := extended[start : start+pw_len]
	return password
}
func Day8Part2(input string) string {
	return ""
}

func parse_day8(input string) (seed string, start, len int) {
	lines := slices.Collect(strings.Lines(input))
	seed = strings.Fields(lines[0])[1]
	start = utils.ParseInt(strings.Fields(lines[1])[2])
	len = utils.ParseInt(strings.Fields(lines[2])[2])
	return
}

func extend(s string, target_len int) string {
	for i := 1; len(s) < target_len; i++ {
		start := i - 1
		chunk := s[start : start+i]
		chunk = string(utils.Reverse([]byte(chunk)))
		s += chunk
	}
	return s
}

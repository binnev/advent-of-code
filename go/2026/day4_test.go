package _2026

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

const day4_example = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`

const day4_example2 = `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
`

func Test_Day4Part1(t *testing.T) {
	result := Day4Part1(day4_example)
	assert.Equal(t, "16", result)
}
func Test_Day4Part2(t *testing.T) {
	result := Day4Part2(day4_example2)
	assert.Equal(t, "16", result)
}

func Test_find_shortest_pattern(t *testing.T) {
	testcases := []struct {
		input    string
		expected string
	}{
		{
			input:    "r",
			expected: "r",
		},
		{
			input:    "rrrrrrrr",
			expected: "r",
		},
		{
			input:    "rg",
			expected: "rg",
		},
		{
			input:    "rgrgrgrg",
			expected: "rg",
		},
		{
			input:    "rgrgrgrgo",
			expected: "rgrgrgrgo",
		},
		{
			input:    "rgrgorgrg",
			expected: "rgrgo",
		},
		{
			input:    "rgbrgbrgbr",
			expected: "rgb",
		},
		{
			input:    "?rv",
			expected: "vr",
		},
		// {
		// 	input:    "o??v???y",
		// 	expected: "ovyvo",
		// },
		// {
		// 	input:    "??bg?v??",
		// 	expected: "bvbg",
		// },
		// {
		// 	input:    "??b?????",
		// 	expected: "b",
		// },
		// {
		// 	input:    "?????",
		// 	expected: "b",
		// },
	}
	for _, tc := range testcases {
		t.Run(tc.input, func(t *testing.T) {
			result := find_shortest_pattern(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func Test_does_pattern_match(t *testing.T) {
	testcases := []struct {
		pattern, s, expected string
	}{
		{
			pattern:  "vr",
			s:        "?rv",
			expected: "vr",
		},
		{
			pattern:  "rrv",
			s:        "?rv",
			expected: "rrv",
		},
		{
			pattern:  "rv",
			s:        "?rv",
			expected: "",
		},
		{
			pattern:  "rv",
			s:        "rvrorvro",
			expected: "",
		},
		{
			pattern:  "rvro",
			s:        "rvrorvro",
			expected: "rvro",
		},
		{
			pattern:  "rv",
			s:        "rvr?r?ro",
			expected: "",
		},
		{
			pattern:  "rvro",
			s:        "rvr?r?ro",
			expected: "rvro",
		},
		{
			pattern:  "r",
			s:        "????",
			expected: "r",
		},
		{
			pattern:  "r",
			s:        "???b",
			expected: "",
		},
		{
			pattern:  "b",
			s:        "???b",
			expected: "b",
		},
		{
			pattern:  "rv", // not the shortest, but it does match
			s:        "????",
			expected: "rv",
		},
		{
			// If the wildcard in the pattern never meets any real characters in
			// the string, then it is never resolved and the output also
			// contains a wildcard
			pattern:  "?",
			s:        "????",
			expected: "?",
		},
		{
			pattern:  "?r",
			s:        "v",
			expected: "vr",
		},
	}
	for _, tc := range testcases {
		t.Run(fmt.Sprintf("%v:%v", tc.pattern, tc.s), func(t *testing.T) {
			result := does_pattern_match([]byte(tc.pattern), []byte(tc.s))
			assert.Equal(t, tc.expected, result)
		})
	}
}

func Test_join_lines(t *testing.T) {
	result := join_lines(day4_example2)
	expected := "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r"
	assert.Equal(t, expected, result)
}

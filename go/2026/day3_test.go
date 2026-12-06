package _2026

import (
	"advent/data_structures/matrix"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Day3Part1(t *testing.T) {
	testcases := []TestCase{
		{
			input: `
#...#
.....
.....
.....
#...#
`,
			expected: "1",
		},
		{
			input: `
.#..#
.....
.....
.#..#
.....
`,
			expected: "1",
		},
		{
			input: `
.....
.....
.##..
.##..
.....
`,
			expected: "1",
		},
		{
			input: `
#.###
.##.#
##.##
.#.#.
.##.#
`,
			expected: "1",
		},
		{
			input: `
#..#
.##.
.##.
#..#
`,
			expected: "2",
		},
		{
			input: `
#...#
.....
..#.#
.....
#.#.#
`,
			expected: "2",
		},
		{
			input: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`,
			expected: "2",
		},
		{
			input: `
.##..
.##.#
.....
#.##.
..##.
`,
			expected: "2",
		},
		{
			input: `
#.#.#
.....
#.#.#
.....
#.#.#
`,
			expected: "5",
		},
		{
			input: `
#####
#####
#####
#####
#####
`,
			expected: "30",
		},
	}
	for _, tc := range testcases {
		t.Run(tc.input, func(t *testing.T) {
			result := Day3Part1(tc.input)
			assert.Equal(t, tc.expected, result)
		})
		break
	}
}

func Test_get_unique_squares(t *testing.T) {
	testcases := []struct {
		input    string
		expected int
	}{
		{
			input: `
..
..
`,
			expected: 1,
		},
		{
			input: `
...
...
`,
			expected: 2,
		},
		{
			input: `
..
..
..
`,
			expected: 2,
		},
		{
			input: `
..
..
..
..
`,
			expected: 3,
		},
		{
			input: `
...
...
...
`,
			expected: 5,
		},
		{
			input: `
#####
#####
#####
#####
#####
`,
			expected: 30,
		},
	}
	for _, tc := range testcases {
		t.Run(tc.input, func(t *testing.T) {
			forest := matrix.FromString(strings.TrimSpace(tc.input), "")
			squares := get_unique_squares(forest)
			assert.Equal(t, tc.expected, len(squares))
		})
	}
}

func Test_is_square_valid(t *testing.T) {
	testcases := []struct {
		description string
		input       string
		square      Square
		expected    bool
	}{
		{
			description: "hit",
			input: `
#####
#####
#####
#####
#####
`,
			square:   Square{x_min: 0, x_max: 1, y_min: 0, y_max: 1},
			expected: true,
		},
		{
			description: "miss (empty)",
			input: `
.....
.....
.....
.....
.....
`,
			square:   Square{x_min: 0, x_max: 1, y_min: 0, y_max: 1},
			expected: false,
		},
		{
			description: "miss (out of bounds)",
			input: `
#####
#####
#####
#####
#####
`,
			square:   Square{x_min: 0, x_max: 69, y_min: 0, y_max: 420},
			expected: false,
		},
	}
	for _, tc := range testcases {
		t.Run(tc.description, func(t *testing.T) {
			forest := matrix.FromString(strings.TrimSpace(tc.input), ".")
			result := is_square_valid(forest, tc.square)
			assert.Equal(t, tc.expected, result)
		})
	}
}

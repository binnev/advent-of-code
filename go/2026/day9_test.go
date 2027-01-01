package _2026

import (
	"advent/data_structures/matrix"
	"advent/data_structures/set"
	"advent/utils"
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const day9_example = `...#..
......
F...F.
L..7..
......
...#..
`

func Test_Day9Part1(t *testing.T) {
	result := Day9Part1(day9_example)
	assert.Equal(t, "290521", result)
}
func Test_Day9Part2(t *testing.T) {
	result := Day9Part2(day9_example)
	assert.Equal(t, "", result)
}

func Test_get_print_time(t *testing.T) {
	testcases := []struct {
		description  string
		board_string string
		expected     int
	}{
		{
			description: "tiny",
			board_string: `
F-7
|#|
L-J
`,
			expected: 50104,
		},
		{
			description: "larger",
			board_string: `
F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J
`,
			expected: 1853455,
		},
		{},
	}
	for _, tc := range testcases {
		t.Run(tc.description, func(t *testing.T) {
			board := matrix.FromString(strings.TrimSpace(tc.board_string), "")
			time := get_print_time(board)
			assert.Equal(t, tc.expected, time)
		})
	}
}

func Test_deduce_damaged_traces(t *testing.T) {
	board := matrix.FromString(strings.TrimSpace(`
..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........
`), "")
	new := matrix.Matrix{}
	utils.Print("new\n%v\n", new.String())
	maps.Copy(new, board)
	utils.Print("new after copy:\n%v\n", new.String())
	expected := matrix.FromString(strings.TrimSpace(`
F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J
`), "")
	new = deduce_damaged_traces(new)
	expected_str := expected.String()

	utils.Print("new after deduce:\n%v\n", new.String())
	utils.Print("expected\n%v\n", expected_str)

	assert.Equal(t, expected_str, new.String())
}

func Test_get_connected_directions(t *testing.T) {
	testcases := []struct {
		neighbours          map[string]rune
		expected_directions []string
	}{
		{
			neighbours: map[string]rune{
				NORTH: 'F',
				EAST:  '|',
				SOUTH: '.',
			},
			expected_directions: []string{NORTH, SOUTH},
		},
		{
			neighbours: map[string]rune{
				NORTH: '.',
				SOUTH: '|',
				WEST:  '|',
				EAST:  'F',
			},
			expected_directions: []string{SOUTH, NORTH},
		},
		{
			neighbours: map[string]rune{
				NORTH: '.',
				SOUTH: '.',
				WEST:  '-',
				EAST:  '-',
			},
			expected_directions: []string{WEST, EAST},
		},
		{
			neighbours: map[string]rune{
				NORTH: '.',
				SOUTH: '.',
				WEST:  '.',
				EAST:  '.',
			},
			expected_directions: []string{"", ""},
		},
		{
			neighbours: map[string]rune{
				NORTH: '.',
				SOUTH: 'J',
				WEST:  '|',
				EAST:  'J',
			},
			expected_directions: []string{SOUTH, EAST},
		},
		{
			neighbours: map[string]rune{
				SOUTH: '.',
				WEST:  '.',
				EAST:  '.',
			},
			expected_directions: []string{"", ""},
		},
		{
			neighbours: map[string]rune{
				WEST: '.',
				EAST: '.',
			},
			expected_directions: []string{WEST, EAST},
		},
	}
	for _, tc := range testcases {
		t.Run("", func(t *testing.T) {
			d1, d2 := get_connected_directions(tc.neighbours)
			expected := set.FromSlice(tc.expected_directions)
			assert.Equal(t, expected, set.FromSlice([]string{d1, d2}))
		})
	}
}

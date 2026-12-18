package _2026

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const day7_example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`

func Test_Day7Part1(t *testing.T) {
	result := Day7Part1(day7_example)
	assert.Equal(t, "10185,13797", result)
}
func Test_Day7Part2(t *testing.T) {
	result := Day7Part2(day7_example)
	assert.Equal(t, "", result)
}

func Test_(t *testing.T) {
	locs := parse_locations(day7_example)
	assert.Equal(t, Absolute{10606, 13707}, locs["A"])
	assert.Equal(t, Relative{17, -161, "A"}, locs["B"])
}

func Test_test_parse_loc(t *testing.T) {
	testcases := []struct {
		line          string
		expected_name string
		expected_pos  LazyLoc
	}{
		{
			line:          "A is at 10606,13707",
			expected_name: "A",
			expected_pos:  Absolute{10606, 13707},
		},
		{
			line:          "B is +17,-161 from A",
			expected_name: "B",
			expected_pos:  Relative{17, -161, "A"},
		},
		{
			line:          "C is -91,+60 from D",
			expected_name: "C",
			expected_pos:  Relative{-91, 60, "D"},
		},
		{
			line:          "E is at 10379,13888",
			expected_name: "E",
			expected_pos:  Absolute{10379, 13888},
		},
		{
			line:          "G is +0,-0 from H",
			expected_name: "G",
			expected_pos:  Relative{0, 0, "H"},
		},
		{
			line:          "SHOVEL is between F and C",
			expected_name: "SHOVEL",
			expected_pos:  Between{"F", "C"},
		},
		{
			line:          "F is at 9960,13817",
			expected_name: "F",
			expected_pos:  Absolute{9960, 13817},
		},
		{
			line:          "D is between E and B",
			expected_name: "D",
			expected_pos:  Between{"E", "B"},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.line, func(t *testing.T) {
			name, pos := parse_loc(tc.line)
			assert.Equal(t, tc.expected_pos, pos)
			assert.Equal(t, tc.expected_name, name)
		})
	}
}

func Test_get_halfway(t *testing.T) {
	assert.Equal(t, 122, get_halfway(121, 123))
	assert.Equal(t, 460, get_halfway(456, 464))
}

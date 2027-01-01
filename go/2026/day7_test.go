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

//	func Test_Day7Part1(t *testing.T) {
//		result := Day7Part1(day7_example)
//		assert.Equal(t, "10185,13797", result)
//	}
// func Test_Day7Part2(t *testing.T) {
// 	result := Day7Part2(day7_example)
// 	assert.Equal(t, "", result)
// }

func Test_parse_constraints(t *testing.T) {
	locs := parse_constraints(day7_example)
	assert.Equal(t, Absolute{"A", 10606, 13707}, locs[0])
	assert.Equal(t, Relative{"B", 17, -161, "A"}, locs[1])
}

func Test_test_parse_con(t *testing.T) {
	testcases := []struct {
		line     string
		expected Constraint
	}{
		{
			line:     "A is at 10606,13707",
			expected: Absolute{"A", 10606, 13707},
		},
		{
			line:     "B is +17,-161 from A",
			expected: Relative{"B", 17, -161, "A"},
		},
		{
			line:     "C is -91,+60 from D",
			expected: Relative{"C", -91, 60, "D"},
		},
		{
			line:     "E is at 10379,13888",
			expected: Absolute{"E", 10379, 13888},
		},
		{
			line:     "G is +0,-0 from H",
			expected: Relative{"G", 0, 0, "H"},
		},
		{
			line:     "SHOVEL is between F and C",
			expected: Between{"SHOVEL", "F", "C"},
		},
		{
			line:     "F is at 9960,13817",
			expected: Absolute{"F", 9960, 13817},
		},
		{
			line:     "D is between E and B",
			expected: Between{"D", "E", "B"},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.line, func(t *testing.T) {
			con := parse_constraint(tc.line)
			assert.Equal(t, tc.expected, con)
		})
	}
}

func Test_get_halfway(t *testing.T) {
	assert.Equal(t, 122, get_halfway(121, 123))
	assert.Equal(t, 460, get_halfway(456, 464))
	assert.Equal(t, 0, get_halfway(-69, 69))
	assert.Equal(t, 0, get_halfway(69, -69))
	assert.Equal(t, 50, get_halfway(0, 100))
	assert.Equal(t, 50, get_halfway(100, 0))
	assert.Equal(t, -50, get_halfway(0, -100))
	assert.Equal(t, -50, get_halfway(-100, 0))
}

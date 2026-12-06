package _2026

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const example_day1 = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func Test_Day1Part1(t *testing.T) {
	result := Day1Part1(example_day1)
	assert.Equal(t, "186276", result)
}

func Test_Day1Part2(t *testing.T) {
	result := Day1Part2(example_day1)
	assert.Equal(t, "193050", result)
}

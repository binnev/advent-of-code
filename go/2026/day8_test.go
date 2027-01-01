package _2026

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const day8_example = `Seed: abcde
Password start: 60
Password length: 8
`

func Test_Day8Part1(t *testing.T) {
	result := Day8Part1(day8_example)
	assert.Equal(t, "dceacbed", result)
}
func Test_Day8Part2(t *testing.T) {
	result := Day8Part2(day8_example)
	assert.Equal(t, "", result)
}

func Test_parse_day8(t *testing.T) {
	seed, start, len := parse_day8(day8_example)
	assert.Equal(t, "abcde", seed)
	assert.Equal(t, 60, start)
	assert.Equal(t, 8, len)
}

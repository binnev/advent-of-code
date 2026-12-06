package _2026

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const example_day2 = `roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv`

type TestCase struct {
	Input    string
	Expected string
}

func Test_Day2Part1(t *testing.T) {
	testcases := []TestCase{
		{Input: "obbvb", Expected: "16"},
		{Input: "roygbv", Expected: "11"},
		{Input: "vbgyor", Expected: "30"},
		{Input: "vvvvvv", Expected: "35"},
	}
	for _, tc := range testcases {
		t.Run(tc.Input, func(t *testing.T) {
			result := Day2Part1(tc.Input)
			assert.Equal(t, tc.Expected, result)
		})
	}
}

func Test_Day2Part2(t *testing.T) {
	testcases := []TestCase{
		{Input: "rybryb", Expected: "32"},
		{Input: "groovyyoyo", Expected: "55"},
		{Input: "roygbvroygbvroygbv", Expected: "103"},
	}
	for _, tc := range testcases {
		t.Run(tc.Input, func(t *testing.T) {
			result := Day2Part2(tc.Input)
			assert.Equal(t, tc.Expected, result)
		})
	}
}

func Test_get_distance(t *testing.T) {
	sequence := "roygbv"
	assert.Equal(t, 6, get_distance('r', 'r', sequence))
	assert.Equal(t, 1, get_distance('r', 'o', sequence))
	assert.Equal(t, 5, get_distance('r', 'v', sequence))
	assert.Equal(t, 1, get_distance('v', 'r', sequence))
	assert.Equal(t, 5, get_distance('v', 'b', sequence))
	assert.Equal(t, 3, get_distance('o', 'b', sequence))
}

func Test_sort_program(t *testing.T) {
	sequence := "roygbv"
	assert.Equal(t, "rrbbyy", sort_program("rybryb", sequence))
	assert.Equal(t, "rvvvbg", sort_program("vrvbvg", sequence))
}

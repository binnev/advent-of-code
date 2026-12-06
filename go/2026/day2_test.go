package _2026

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type TestCase struct {
	input    string
	expected string
}

func Test_Day2Part1(t *testing.T) {
	testcases := []TestCase{
		{input: "obbvb", expected: "16"},
		{input: "roygbv", expected: "11"},
		{input: "vbgyor", expected: "30"},
		{input: "vvvvvv", expected: "35"},
	}
	for _, tc := range testcases {
		t.Run(tc.input, func(t *testing.T) {
			result := Day2Part1(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func Test_Day2Part2(t *testing.T) {
	testcases := []TestCase{
		{input: "rybryb", expected: "32"},
		{input: "groovyyoyo", expected: "55"},
		{input: "roygbvroygbvroygbv", expected: "103"},
	}
	for _, tc := range testcases {
		t.Run(tc.input, func(t *testing.T) {
			result := Day2Part2(tc.input)
			assert.Equal(t, tc.expected, result)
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

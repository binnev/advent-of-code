package _2026

import (
	. "advent/utils"
	"testing"
)

func Test2026(t *testing.T) {
	RunAdventTestCases(t, []AdventTestCase{
		{Day: "2026/day1", Func: Day1Part1, Expected: "138371296"},
		// {Day: "2026/day1", Func: Day1Part2, Expected: ""},
	})
}

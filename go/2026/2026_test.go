package _2026

import (
	. "advent/utils"
	"testing"
)

func Test2026(t *testing.T) {
	RunAdventTestCases(t, []AdventTestCase{
		{Day: "2026/day1", Func: Day1Part1, Expected: "138371296"},
		{Day: "2026/day1", Func: Day1Part2, Expected: "445611491"},
		{Day: "2026/day2", Func: Day2Part1, Expected: "3268"},
		{Day: "2026/day2", Func: Day2Part2, Expected: "5575"},
		{Day: "2026/day3", Func: Day3Part1, Expected: "336"},
		{Day: "2026/day3", Func: Day3Part2, Expected: "1548"},
		{Day: "2026/day4", Func: Day4Part1, Expected: "7862"},
		{Day: "2026/day4", Func: Day4Part2, Expected: "1749"},
		{Day: "2026/day5", Func: Day5Part1, Expected: "18787"},
		{Day: "2026/day5", Func: Day5Part2, Expected: "41068008"},
		// {Day: "2026/day7", Func: Day7Part1, Expected: "15512,14274"},
		{Day: "2026/day8", Func: Day8Part1, Expected: "hbcqvrhdnhbnvrhb"},
		{Day: "2026/day9", Func: Day9Part1, Expected: "8071106047"},
	})
}

package _2026

import (
	"advent/utils"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func Day1Part1(input string) string {
	numbers := parse_day1(input)
	counts := utils.Count(numbers)
	unique := maps.Keys(counts)
	descending := func(i int) int { return -counts[i] }
	top3 := utils.TopNIter(unique, descending, 3)
	prod := utils.Product(top3)
	return fmt.Sprint(prod)
}

func Day1Part2(input string) string {
	numbers := parse_day1(input)
	counts := utils.Count(numbers)
	unique := maps.Keys(counts)
	ascending := func(i int) int { return counts[i] }
	btm3 := utils.TopNIter(unique, ascending, 3)
	fmt.Println(btm3)
	prod := utils.Product(btm3)
	return fmt.Sprint(prod)
}

func parse_day1(input string) []int {
	lines := slices.Collect(strings.Lines(input))
	lines = utils.Map(strings.TrimSpace, lines)
	return utils.Map(utils.ParseInt, lines)
}

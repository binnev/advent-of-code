package _2026

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

const day5_example = `[9] [*9] [/2] [1->9] [oct] [bksp]
`

func Test_Day5Part1(t *testing.T) {
	result := Day5Part1(day5_example)
	assert.Equal(t, "4268", result)
}
func Test_Day5Part2(t *testing.T) {
	result := Day5Part2(day5_example)
	assert.Equal(t, "35332647", result)
}

func Test_instructions(t *testing.T) {
	testcases := []struct {
		instruction Instruction
		number      int
		expected    int
	}{
		{
			instruction: Div{7},
			number:      118,
			expected:    16,
		},
		{
			instruction: Div{7},
			number:      16,
			expected:    2,
		},
		{
			instruction: Div{2},
			number:      5,
			expected:    2,
		},
		{
			instruction: Div{2},
			number:      0,
			expected:    0,
		},
		{
			instruction: Mult{3},
			number:      4,
			expected:    12,
		},
		{
			instruction: Mult{0},
			number:      4,
			expected:    0,
		},
		{
			instruction: Mult{4},
			number:      0,
			expected:    0,
		},
		{
			instruction: Append{3},
			number:      0,
			expected:    3,
		},
		{
			instruction: Append{3},
			number:      4,
			expected:    43,
		},
		{
			instruction: Replace{from: 1, to: 8},
			number:      101,
			expected:    808,
		},
		{
			instruction: Replace{from: 0, to: 8},
			number:      0,
			expected:    8,
		},
		{
			instruction: Replace{from: 1, to: 8},
			number:      0,
			expected:    0,
		},
		{
			instruction: Bksp{},
			number:      69,
			expected:    6,
		},
		{
			instruction: Bksp{},
			number:      6,
			expected:    0,
		},
		{
			instruction: Bksp{},
			number:      0,
			expected:    0,
		},
		{
			instruction: Oct{},
			number:      123,
			expected:    173,
		},
		{
			instruction: Oct{},
			number:      173,
			expected:    255,
		},
		{
			instruction: Oct{},
			number:      74,
			expected:    112,
		},
	}
	for _, tc := range testcases {
		name := fmt.Sprintf("%v %v %v", tc.number, tc.instruction, tc.expected)
		t.Run(name, func(t *testing.T) {
			result := tc.instruction.apply(tc.number)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func Test_parse_instruction(t *testing.T) {
	testcases := []struct {
		s        string
		expected Instruction
	}{
		{"[3]", Append{3}},
		{"[*69]", Mult{69}},
		{"[/420]", Div{420}},
		{"[6->9]", Replace{6, 9}},
		{"[oct]", Oct{}},
		{"[bksp]", Bksp{}},
	}
	for _, tc := range testcases {
		t.Run(tc.s, func(t *testing.T) {
			result := parse_instruction(tc.s)
			assert.Equal(t, tc.expected, result)
		})
	}
}

package _2026

import (
	"advent/data_structures/set"
	"advent/utils"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func Day5Part1(input string) string {
	instructions := parse_instructions(input)
	numbers := set.Set[int]{}
	for _, i1 := range instructions {
		for _, i2 := range instructions {
			for _, i3 := range instructions {
				n := 0
				n = i1.apply(n)
				n = i2.apply(n)
				n = i3.apply(n)
				numbers.Add(n)
			}
		}
	}
	prod := utils.Sum(slices.Collect(maps.Keys(numbers)))
	return fmt.Sprint(prod)
}
func Day5Part2(input string) string {
	return ""
}

// An instruction manipulates an integer. Any state it needs to do this must be
// baked in.
type Instruction interface {
	apply(int) int
	String() string
}

// [A]
type Append struct{ digit int }

func (a Append) apply(number int) int {
	return number*10 + a.digit
}
func (a Append) String() string { return fmt.Sprintf("[%v]", a.digit) }

// [*A]
type Mult struct{ n int }

func (m Mult) apply(number int) int {
	return number * m.n
}
func (m Mult) String() string { return fmt.Sprintf("[*%v]", m.n) }

// [/A]
type Div struct{ n int }

func (d Div) apply(number int) int {
	return number / d.n
}
func (d Div) String() string { return fmt.Sprintf("[/%v]", d.n) }

// [A->B]
type Replace struct{ from, to int }

func (r Replace) apply(number int) int {
	s := fmt.Sprint(number)
	s = strings.ReplaceAll(s, fmt.Sprint(r.from), fmt.Sprint(r.to))
	return utils.ParseInt(s)
}
func (r Replace) String() string { return fmt.Sprintf("[%v->%v]", r.from, r.to) }

// [oct]
type Oct struct{}

func (o Oct) apply(number int) int {
	octal_string := fmt.Sprintf("%o", number)
	return utils.ParseInt(octal_string)
}
func (o Oct) String() string { return "[oct]" }

// [bksp]
type Bksp struct{}

func (b Bksp) apply(number int) int {
	return number / 10
}
func (b Bksp) String() string { return "[bksp]" }

func parse_instruction(s string) Instruction {
	char := s[1]
	number_rx := regexp.MustCompile(`(\d+)`)
	switch char {
	case '*':
		number_match := number_rx.FindAllStringSubmatch(s, -1)
		n, _ := strconv.Atoi(number_match[0][1])
		return Mult{n}
	case '/':
		number_match := number_rx.FindAllStringSubmatch(s, -1)
		n, _ := strconv.Atoi(number_match[0][1])
		return Div{n}
	case 'b':
		return Bksp{}
	case 'o':
		return Oct{}
	default: // must be a digit
		number_match := number_rx.FindAllStringSubmatch(s, -1)
		n, _ := strconv.Atoi(number_match[0][1])
		// could be [3] or [3->6]
		switch s[2] {
		case '-': // start of the "->" arrow
			n2, _ := strconv.Atoi(number_match[1][1])
			return Replace{n, n2}
		default:
			return Append{n}
		}
	}
}

func parse_instructions(input string) []Instruction {
	return utils.Map(parse_instruction, strings.Fields(input))
}

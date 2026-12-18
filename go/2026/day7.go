package _2026

import (
	"advent/data_structures/coord"
	"advent/utils"
	"fmt"
	"slices"
	"strings"
)

// I think we need two steps:
// 1: filter the instructions to find only those relevant to the shovel
// 2: work UP from the known instructions
func Day7Part1(input string) string {
	cons := parse_constraints(input)
	x, y := get_coord("SHOVEL", cons, 0).Unpack()
	return fmt.Sprintf("%v,%v", x, y)
}
func Day7Part2(input string) string {
	cons := parse_constraints(input)
	x, y := get_coord("X", cons, 0).Unpack()
	return fmt.Sprintf("%v,%v", x, y)
}

// An object that does not necessarily know its absolute coordinates, but is
// capable of fetching them with `get_coord`.
type Constraint interface {
	// Does the constraint concern the position with `name`
	is_relevant(name string) bool
}
type Constraints []Constraint

// Location that knows its absolute coords
type Absolute struct {
	name string
	x, y int
}

func (loc Absolute) is_relevant(name string) bool {
	return name == loc.name
}

// Knows its position relative to another location
type Relative struct {
	name   string
	dx, dy int
	from   string
}

func (loc Relative) is_relevant(name string) bool {
	return name == loc.name || name == loc.from
}

// Knows that it is exactly halfway between two other locations
type Between struct {
	name, left, right string
}

func (loc Between) is_relevant(name string) bool {
	return name == loc.name || name == loc.left || name == loc.right
}

// This is how we assert a struct implements an interface in Go.
var _ Constraint = (*Between)(nil)
var _ Constraint = (*Absolute)(nil)
var _ Constraint = (*Relative)(nil)

func get_coord(name string, cons Constraints, depth int) coord.Coord {
	if depth > 50 {
		panic(("WE HAVE DELVED TOO GREEDILY AND TOO DEEP"))
	}

	// TODO: could speed this up by indexing the constraints by name
	relevant_constraints := filter_constraints(name, cons)
	utils.Print(
		"Found %v relevant constraints for %v",
		len(relevant_constraints),
		name,
	)

	// Attempt first to find an Absolute constraint, so we don't end up in
	// infinite loops
	for _, con := range relevant_constraints {
		switch abs := con.(type) {
		case Absolute:
			return coord.Coord{abs.x, abs.y}
		}
	}
	utils.Print("Found no Absolute constraints for %v", name)

	for _, con := range relevant_constraints {
		switch v := con.(type) {
		case Relative:
			utils.Print(
				"Found Relative: %v is %v,%v from %v",
				v.name, v.dx, v.dy, v.from,
			)
			if name == v.name {
				// Con: "A is +1,-2 right B", name; "A"
				utils.Print(
					"%v is the left term; finding right term %v",
					name, v.from,
				)
				right := get_coord(v.from, cons, depth+1)
				return coord.Coord{
					right[0] + v.dx,
					right[1] + v.dy,
				}
			} else {
				// Con: "A is +1,-2 from B", name; "B"
				utils.Print(
					"%v is the right term; finding left term %v",
					name, v.name,
				)
				left := get_coord(v.name, cons, depth+1)
				return coord.Coord{
					left[0] - v.dx,
					left[1] - v.dy,
				}
			}
		case Between:
			utils.Print(
				"Found Between: %v is between %v and %v",
				v.name, v.left, v.right,
			)
			switch name {
			case v.name:
				// Con: "A is between B and C", name: "A"
				utils.Print(
					"%v is the 'a' term; finding 'b' and 'c' terms %v and %v",
					name, v.left, v.right,
				)
				b := get_coord(v.left, cons, depth+1)
				c := get_coord(v.right, cons, depth+1)
				return coord.Coord{
					get_halfway(b[0], c[0]),
					get_halfway(b[1], c[1]),
				}
			case v.left:
				// Con: "A is between B and C", name: "B"
				// B = 2A - C
				utils.Print(
					"%v is the 'b' term; finding 'a' and 'c' terms %v and %v",
					name, v.name, v.right,
				)
				a := get_coord(v.name, cons, depth+1)
				c := get_coord(v.right, cons, depth+1)
				x := 2*a[0] - c[0]
				y := 2*a[1] - c[1]
				return coord.Coord{x, y}
			case v.right:
				// Con: "A is between B and C", name: "C"
				// C = 2A - B
				utils.Print(
					"%v is the 'c' term; finding 'a' and 'b' terms %v and %v",
					name, v.name, v.left,
				)
				a := get_coord(v.name, cons, depth+1)
				b := get_coord(v.left, cons, depth+1)
				x := 2*a[0] - b[0]
				y := 2*a[1] - b[1]
				return coord.Coord{x, y}
			}
		}
	}
	panic("Unreachable!")
}

func filter_constraints(name string, cons Constraints) Constraints {
	return utils.Filter(
		func(c Constraint) bool { return c.is_relevant(name) },
		cons,
	)
}

func parse_constraint(line string) Constraint {
	parts := strings.Fields(line)
	name := parts[0]
	if parts[2] == "at" {
		coords := parts[3]
		coord_strings := strings.Split(coords, ",")
		x := utils.ParseInt(coord_strings[0])
		y := utils.ParseInt(coord_strings[1])
		return Absolute{name, x, y}
	}
	if parts[2] == "between" {
		left := parts[3]
		right := parts[5]
		return Between{name, left, right}
	}
	delta_strings := strings.Split(parts[2], ",")
	dx := utils.ParseInt(delta_strings[0])
	dy := utils.ParseInt(delta_strings[1])
	from := parts[4]
	return Relative{name, dx, dy, from}
}

func parse_constraints(input string) Constraints {
	lines := slices.Collect(strings.Lines(strings.TrimSpace(input)))
	return utils.Map(parse_constraint, lines)
}

func get_halfway(left, right int) int {
	return (left + right) / 2
}

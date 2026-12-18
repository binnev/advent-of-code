package _2026

import (
	"advent/data_structures/coord"
	"advent/utils"
	"fmt"
	"strings"
)

// I think we need two steps:
// 1: filter the instructions to find only those relevant to the shovel
// 2: work UP from the known instructions
func Day7Part1(input string) string {
	locs := parse_locations(input)
	x, y := locs["SHOVEL"].get_coord(locs).Unpack()
	return fmt.Sprintf("%v,%v", x, y)
}
func Day7Part2(input string) string {
	return ""
}

// An object that does not necessarily know its absolute coordinates, but is
// capable of fetching them with `get_coord`.
type LazyLoc interface {
	get_coord(locs Locations) coord.Coord
}

// Location that knows its absolute coords
type Absolute struct{ x, y int }

func (loc Absolute) get_coord(locs Locations) coord.Coord {
	return coord.Coord{loc.x, loc.y}
}

// Knows its position relative to another location
type Relative struct {
	dx, dy int
	from   string
}

func (loc Relative) get_coord(locs Locations) coord.Coord {
	from := locs[loc.from]
	from_coord := from.get_coord(locs)
	x, y := from_coord.Unpack()
	return coord.Coord{
		x + loc.dx,
		y + loc.dy,
	}
}

// Knows that it is exactly halfway between two other locations
type Between struct{ left, right string }

func (loc Between) get_coord(locs Locations) coord.Coord {
	left := locs[loc.left].get_coord(locs)
	right := locs[loc.right].get_coord(locs)
	x := get_halfway(left[0], right[0])
	y := get_halfway(left[1], right[1])
	return coord.Coord{x, y}
}

// This is how we assert a struct implements an interface in Go.
var _ LazyLoc = (*Between)(nil)
var _ LazyLoc = (*Absolute)(nil)
var _ LazyLoc = (*Relative)(nil)

type Locations map[string]LazyLoc

func parse_loc(line string) (string, LazyLoc) {
	parts := strings.Fields(line)
	name := parts[0]
	if parts[2] == "at" {
		coords := parts[3]
		coord_strings := strings.Split(coords, ",")
		x := utils.ParseInt(coord_strings[0])
		y := utils.ParseInt(coord_strings[1])
		return name, Absolute{x, y}
	}
	if parts[2] == "between" {
		left := parts[3]
		right := parts[5]
		return name, Between{left, right}
	}
	delta_strings := strings.Split(parts[2], ",")
	dx := utils.ParseInt(delta_strings[0])
	dy := utils.ParseInt(delta_strings[1])
	from := parts[4]
	return name, Relative{dx, dy, from}
}

func parse_locations(input string) Locations {
	lines := strings.Lines(strings.TrimSpace(input))
	locs := Locations{}
	for line := range lines {
		name, loc := parse_loc(line)
		locs[name] = loc
	}
	return locs
}

func get_halfway(left, right int) int {
	dist := utils.AbsInt(left - right)
	smallest := utils.Min([]int{left, right})
	return smallest + (dist / 2)
}

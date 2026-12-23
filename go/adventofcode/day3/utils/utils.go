package utils

import "strings"

type Object = rune

const (
	Tree   Object = '#'
	Ground Object = '.'
)

type Coord struct {
	X int
	Y int
}

func (this Coord) Char(grid Grid) Object {
	if this.X >= len(grid) || this.Y >= len(grid[this.X]) {
		return Ground
	}

	return grid[this.X][this.Y]
}

type Row = []rune
type Grid = []Row

func ParseInput(input string) Grid {
	var rows = strings.Split(input, "\n")
	var grid = make(Grid, len(rows))

	for i, row := range rows {
		grid[i] = []rune(row)
	}

	return grid
}

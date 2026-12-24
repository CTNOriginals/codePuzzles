package utils

import (
	"fmt"

	"codeberg.org/CTNOriginals/colorizer/ansicodes"
)

type Coord struct {
	X int
	Y int
}

func (this Coord) Get(grid Grid) Object {
	if this.X < 0 || this.X >= len(grid) || this.Y < 0 || this.Y >= len(grid[this.X]) {
		return Ground
	}

	return grid[this.Y][this.X]
}

// Kept for part1 to keep functioning
func (this Coord) Char(grid Grid) Object {
	if this.X < 0 || this.X >= len(grid) || this.Y < 0 || this.Y >= len(grid[this.X]) {
		return Ground
	}

	return grid[this.X][this.Y]
}

func (this Coord) Relative(other Coord) Coord {
	return Coord{
		X: other.X - this.X,
		Y: other.Y - this.Y,
	}
}

func (this Coord) Abs() Coord {
	if this.X < 0 {
		this.X *= -1
	}

	if this.Y < 0 {
		this.Y *= -1
	}

	return this
}

func (this Coord) String() string {
	return fmt.Sprintf(
		"%s%d%s%d%s",
		ansicodes.ColorGreen.Ansi(), this.X,
		ansicodes.ColorRed.Ansi(), this.Y,
		ansicodes.StyleReset.Ansi(),
	)
}

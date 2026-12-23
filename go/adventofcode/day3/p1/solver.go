package p1

import (
	. "leetcode_submissions/adventofcode/day3/utils"
)

func countFromCoord(grid Grid, orig Coord) int {
	var count = 0

	for dist := 1; orig.X+dist < len(grid) && orig.Y+dist < len(grid[orig.X]); dist++ {
		var pos = Coord{X: orig.X + dist, Y: orig.Y + dist}

		if pos.Char(grid) != Tree {
			continue
		}

		var h = Coord{X: orig.X, Y: orig.Y + dist}
		var v = Coord{X: orig.X + dist, Y: orig.Y}

		if h.Char(grid) != Tree || v.Char(grid) != Tree {
			continue
		}

		count += 1
	}

	println("\n")

	return count
}

func Solve(input string) int {
	var grid = ParseInput(input)
	var count = 0

	for x, row := range grid {
		for y, char := range row {
			if char != Tree {
				continue
			}

			count += countFromCoord(grid, Coord{X: x, Y: y})
		}
	}

	return count
}

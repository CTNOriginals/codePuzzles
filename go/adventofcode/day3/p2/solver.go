package p2

import (
	"fmt"
	. "leetcode_submissions/adventofcode/day3/utils"
)

func getSquareHole(orig Coord, next Coord) Matrix {
	var rel = orig.Relative(next)
	var rev = next.Relative(orig)

	var bl = Coord{
		X: orig.X - rel.Y,
		Y: orig.Y + rel.X,
	}
	var br = Coord{
		X: next.X + rev.Y,
		Y: next.Y - rev.X,
	}

	fmt.Printf("%s > %s = %s %s\n", orig, next, bl, br)

	return Matrix{orig, next, bl, br}
}

func isSquare(grid Grid, orig Coord, next Coord) bool {
	var matrix = getSquareHole(orig, next)

	if !matrix.OnlyTrees(grid) {
		return false
	}

	return true
}

func Solve(input string) int {
	var grid = ParseInput(input)
	var trees = make([]Coord, 0)
	var count = 0

	for y, row := range grid {
		for x, char := range row {
			if char == Tree {
				trees = append(trees, Coord{X: x, Y: y})
			}
		}
	}

	for i, orig := range trees {
		for _, next := range trees[i+1:] {
			if next.X <= orig.X || next.Y == len(grid)-1 {
				continue
			}

			if isSquare(grid, orig, next) {
				count++
			}
		}
	}

	return count
}

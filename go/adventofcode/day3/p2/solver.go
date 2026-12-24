package p2

import (
	"fmt"
	. "leetcode_submissions/adventofcode/day3/utils"
)

func getSquareHole(grid Grid, orig Coord, next Coord) Matrix {
	var rel = orig.Relative(next)

	var bl = Coord{
		X: orig.X - rel.Y,
		Y: orig.Y + rel.X,
	}

	var br = Coord{
		X: bl.Y,
		Y: next.X,
	}

	fmt.Printf("%s:%s > %s:%s = %s\n", string(orig.Get(grid)), orig, next, string(next.Get(grid)), rel)
	return Matrix{orig, next, bl, br}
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
			if next.X <= orig.X {
				continue
			}

			var matrix = getSquareHole(grid, orig, next)
			if matrix.OnlyTrees(grid) {
				count += 1
				fmt.Printf("%s\n\n", matrix)
			}

		}
	}

	return count
}

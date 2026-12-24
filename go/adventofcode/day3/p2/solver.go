package p2

import (
	"fmt"
	. "leetcode_submissions/adventofcode/day3/utils"
)

/*
#..#..#  ..#....
.......  ....#..
.......  .#....#
#..#..#  ...#...
.......  #....#.
.......  ..#....
#..#..#  ....#..

. . # . . . .
. . . . # . .
. # . . . . #
. . . # . . .
# . . . . # .
. . # . . . .
. . . . # . .
*/

func getSquareHole(grid Grid, orig Coord, next Coord) Matrix {
	var rel = orig.Relative(next)

	var corner = Coord{
		X: orig.X - rel.Y,
		Y: orig.Y - rel.X,
	}.Abs()

	fmt.Printf("%s:%s > %s:%s = %s\n", string(orig.Get(grid)), orig, next, string(next.Get(grid)), rel)
	return Matrix{orig, next, corner}
}

func Solve(input string) int {
	var grid = ParseInput(input)
	var trees = make([]Coord, 0)
	// var size = Coord{X: len(grid), Y: len(grid[0])}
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
			// TODO
			// var rel = orig.Relative(next).Abs()
			// if rel.X >= size.X || rel.Y {
			// 	break
			// }

			if next.X <= orig.X {
				continue
			}

			var matrix = getSquareHole(grid, orig, next)

			fmt.Printf(
				"%s:%s %s:%s\n%s:%s %s:%s\n\n",
				string(matrix[0].Get(grid)),
				matrix[0],
				matrix[1],
				string(matrix[1].Get(grid)),
				string(matrix[2].Get(grid)),
				matrix[2],
				matrix[3],
				string(matrix[3].Get(grid)),
			)
		}
	}

	return count
}

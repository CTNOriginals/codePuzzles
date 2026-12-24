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

func fitsInSquareHole(grid Grid, orig Coord, next Coord) bool {
	var rel = orig.Relative(next)
	fmt.Printf("%s > %s = %s\n", orig, next, rel)
	return false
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

			if fitsInSquareHole(grid, orig, next) {
				count += 1
			}
		}
	}

	return count
}

package p2

import (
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

func Solve(input string) int {
	var grid = ParseInput(input)
	var trees = make([]Coord, 0)
	var count = 0

	for x, row := range grid {
		for y, char := range row {
			if char == Tree {
				trees = append(trees, Coord{X: x, Y: y})
			}
		}
	}

	return count
}

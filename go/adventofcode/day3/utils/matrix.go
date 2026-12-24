package utils

import "fmt"

type Matrix [4]Coord

func (this Matrix) OnlyTrees(grid Grid) bool {
	for _, coord := range this {
		if coord.Get(grid) != Tree {
			return false
		}
	}

	return true
}

func (this Matrix) String() string {
	return fmt.Sprintf(
		"%s %s\n%s %s",
		this[0], this[1], this[2], this[3],
	)
}

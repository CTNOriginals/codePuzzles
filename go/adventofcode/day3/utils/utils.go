package utils

import "strings"

type Object = rune

const (
	Tree   Object = '#'
	Ground Object = '.'
)

type Row = []rune
type Grid = []Row

func ParseInput(input string) Grid {
	var rows = strings.Split(input, "\n")
	var grid = make(Grid, len(rows))

	for i, row := range rows {
		grid[i] = Row(row)
	}

	return grid
}

package day3

import (
	adventofcode "leetcode_submissions/adventofcode"
	"strconv"
	"strings"
)

func inputStringer(input string) string {
	input = strings.Join(strings.Split(input, ""), " ")
	return "\n " + input + "\n"
}

func gridString(input string) string {
	var rows = strings.Split(input, "\n")
	var builder strings.Builder
	var nums = make([]string, len(rows))

	var gap = 1
	var size = len(rows)
	for size > 10 {
		gap++
		size /= 10
	}

	builder.WriteRune('\n')
	builder.WriteString(strings.Repeat(" ", gap))

	for i := range rows[0] {
		nums[i] = strconv.Itoa(i)
	}

	for i := range rows[0] {
		builder.WriteRune(' ')
		builder.WriteString(nums[i])
	}

	for i, row := range rows {
		builder.WriteRune('\n')
		builder.WriteString(strings.Repeat(" ", gap-len(nums[i])))
		builder.WriteString(nums[i])
		builder.WriteRune(' ')
		builder.WriteString(strings.Join(strings.Split(row, ""), " "))
	}

	builder.WriteRune('\n')

	return builder.String()
}

var tests = adventofcode.TestParts{
	adventofcode.P1: []adventofcode.TestCase{
		{
			Input: `#...#
.....
.....
.....
#...#`,
			Expect:   1,
			Stringer: inputStringer,
		},
		{
			Input: `#.###
.##.#
##.##
.#.#.
.##.#`,
			Expect:   1,
			Stringer: inputStringer,
		},
		{
			Input: `#..#
.##.
.##.
#..#`,
			Expect:   2,
			Stringer: inputStringer,
		},
		{
			Input: `#.#.#
.....
#.#.#
.....
#.#.#`,
			Expect:   5,
			Stringer: inputStringer,
		},
		{
			Input: `#####
#####
#####
#####
#####`,
			Expect:   30,
			Stringer: inputStringer,
		},
	},
	adventofcode.P2: []adventofcode.TestCase{
		// 		{
		// 			Input: `#...#
		// .....
		// .....
		// .....
		// #...#`,
		// 			Expect:   1,
		// 			Stringer: inputStringer,
		// 		},
		// 		{
		// 			Input: `.#...
		// ....#
		// .....
		// #....
		// ...#.`,
		// 			Expect:   1,
		// 			Stringer: inputStringer,
		// 		},
		{
			Input: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			Expect:   6,
			Stringer: gridString,
		},
		// 		{
		// 			Input: `#.#....
		// .....#.
		// #.#....
		// .#.....
		// ...#..#
		// #..#...
		// ..#..#.`,
		// 			Expect:   3,
		// 			Stringer: gridString,
		// 		},
	},
}

package day6

import (
	"leetcode_submissions/adventofcode"
	"leetcode_submissions/adventofcode/day6/p1"
	"leetcode_submissions/adventofcode/day6/p2"
)

var solvers = adventofcode.PartSolver{
	adventofcode.P1: p1.Solve,
	adventofcode.P2: p2.Solve,
}

func Test(part adventofcode.Part) {
	adventofcode.Test(solvers[part], tests[part])
}
func Solve(part adventofcode.Part) {
	adventofcode.Solve(solvers[part], data)
}

func init() {
	adventofcode.Entries = append(adventofcode.Entries, adventofcode.Entry{
		Name:  "day6",
		Test:  Test,
		Cases: tests,
		Solve: Solve,
	})
}

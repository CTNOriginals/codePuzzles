package adventofcode

import (
	"fmt"
	"leetcode_submissions/utils"

	"github.com/TwiN/go-color"
)

type TestCase struct {
	Input    Input
	Expect   Output
	Stringer func(input Input) string
}
type TestParts = map[Part][]TestCase

func Test(solver FnSolver, tests []TestCase) {
	var totalTimer = utils.Timer{}
	totalTimer.Set()

	// defer utils.Duration(utils.Track("Total Time"))
	defer func() {
		totalTimer.Stop()
		utils.LogTime("Total Time", totalTimer.Duration())
	}()

	var timer = utils.Timer{}

	for i, test := range tests {
		timer.Set()
		var result = solver(test.Input)
		timer.Stop()

		printResult(test, i, result, timer)
	}
}

func Solve(solver FnSolver, data string) {
	Test(solver, []TestCase{{
		Input:  data,
		Expect: 418,
	}})
}

func printResult(test TestCase, index int, result Output, timer utils.Timer) {
	var isEqual = result == test.Expect
	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))

	var input = test.Input
	if test.Stringer != nil {
		input = test.Stringer(input)
	}

	var output = fmt.Sprintf("%s: %v (%v) %s", color.InBlue(index), input, test.Expect, resultStr)

	utils.LogTime(output, timer.Duration(), "\n")
}

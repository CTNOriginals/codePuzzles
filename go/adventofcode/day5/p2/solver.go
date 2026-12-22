package p2

import (
	"fmt"
	"leetcode_submissions/adventofcode/day5/p1"
	"strings"
)

func Solve(input string) int {
	input = strings.ReplaceAll(input, "[", "")
	input = strings.ReplaceAll(input, "]", "")

	var parts = strings.Split(input, " ")
	var buttons = make(p1.Buttons, len(parts))

	for i, but := range parts {
		var op p1.Operation = p1.ADD

		switch {
		case but[0] == '*':
			op = p1.MUL
		case but[0] == '/':
			op = p1.DIV
		case but[0] == 'o':
			op = p1.OCT
		case but[0] == 'b':
			op = p1.DEL
		case strings.Contains(but, "->"):
			op = p1.REP
		}

		buttons[i] = p1.NewInstruction(op, but)
	}

	var combos = buttons.Combinations(3)
	// fmt.Printf("\n%s\n", combos)

	var numbers = make(map[int]p1.Buttons)
	var sum = 0

	for _, buttons := range combos {
		var display = p1.Display(0)
		for _, inst := range buttons {
			display.Execute(inst)
		}

		fmt.Printf("%d: %s\n", display, buttons)

		if _, exists := numbers[int(display)]; !exists {
			sum += int(display)
			numbers[int(display)] = buttons
		}
	}

	return sum
}

package p1

import "fmt"

func Solve(input string) int {
	var tokens = Tokenize([]rune(input))

	fmt.Printf("%v\n", tokens)

	return 0
}

package p1

import "fmt"

type Node int
type Connections []int
type Data map[Node]Connections

func Solve(input string) int {
	var data = parse([]rune(input))

	for k, v := range data {
		fmt.Printf("%d: %v\n", k, v)
	}

	return 0
}

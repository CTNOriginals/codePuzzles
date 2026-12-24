package p1

import "fmt"

type Node = int
type Connections []int
type Data map[Node]Connections

func Solve(input string) int {
	var data, list = parse([]rune(input))

	for _, key := range list {
		fmt.Printf("%d: %v\n", key, data[key])
	}

	return 0
}

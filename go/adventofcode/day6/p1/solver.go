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

	var node = list[0]
	var conns, _ = data[node]

	for cycle := range 100 {
		if len(conns) == 0 {
			continue
		}
		var i = cycle % len(conns)

		fmt.Printf("%d(%d): %d > %d\n", cycle, i, node, conns[i])
		node = conns[i]
		conns, _ = data[node]

		// if !exist {
		// 	break
		// }
	}

	return 0
}

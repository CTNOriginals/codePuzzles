package p1

import "fmt"

func Solve(input string) int {
	var data, list = parse([]rune(input))

	for _, id := range list {
		fmt.Printf("%s\n", (*data)[id])
	}
	println("")

	var seen = make([]ID, 0)

	(*data)[6].WalkOut(&seen, func(node *Node) {
		fmt.Printf("%s\n", node)
	})

	return 0
}

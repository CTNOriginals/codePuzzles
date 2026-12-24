package p1

import "fmt"

func toNumber(str []rune) int {
	var result = 0
	var pow = 1

	// fmt.Printf("toNum: %s %v\n", string(str), str)

	for i := len(str) - 1; i >= 0; i-- {
		var num = int(str[i] - 48)
		result += num * pow
		pow *= 10
	}

	return result
}

type cursorFn func(stream []rune, char rune, eof bool) bool

func cursor(input []rune, fn cursorFn) {
	var content []rune = make([]rune, len(input))
	copy(content, input)

	fmt.Printf("%s\n", string(input))

	for i := 0; i < len(content); i++ {
		fmt.Printf("%d: %s %s\n", i, string(content[:i]), string(content[i]))
		if !fn(content[:i], content[i], i < len(content)-1) {
			continue
		}

		content = content[i:]
		i = 0
	}
}

func parseLine(line []rune) (Node, Connections) {
	var node = 0
	var conns = make(Connections, 0)

	cursor(line, func(stream []rune, char rune, eof bool) bool {
		switch char {
		case '-':
			node = toNumber(stream)
		case ',':
			conns = append(conns, toNumber(stream))
		default:
			return false
		}

		if eof {
			conns = append(conns, toNumber(append(stream, char)))
		}

		return true
	})
	fmt.Printf("%d %v\n", node, conns)

	return Node(node), conns
}

func parse(input []rune) Data {
	var data = make(Data)

	cursor(input, func(stream []rune, char rune, _ bool) bool {
		switch char {
		case '\n':
			var node, conn = parseLine(stream)
			data[node] = conn
		default:
			return false
		}

		return true
	})

	return data
}

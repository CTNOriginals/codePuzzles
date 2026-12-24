package p1

func toNumber(str []rune) int {
	var pow = 1
	var result = 0

	for i := len(str) - 1; i >= 0; i-- {
		var num = int(str[i] - 48)
		result += num * pow
		pow *= 10
	}

	return result
}

func parseLine(line []rune) (Node, Connections) {
	var node int
	var conns = make(Connections, 0)

	var pos = 0
	for i, char := range line {
		switch char {
		case '-':
			node = toNumber(line[pos:i])
		case ',':
			conns = append(conns, toNumber(line[pos:i]))
		default:
			continue
		}

		pos = i + 1
	}

	conns = append(conns, toNumber(line[pos:]))

	return Node(node), conns
}

func parse(input []rune) (Data, []Node) {
	var data = make(Data)
	var list = make([]Node, 0)
	var pos = 0

	var push = func(i int) {
		var node, conns = parseLine(input[pos:i])
		pos = i + 1
		data[node] = conns
		list = append(list, node)
	}

	for i, char := range input {
		if char != '\n' {
			continue
		}

		push(i)
	}

	push(len(input))

	return data, list
}

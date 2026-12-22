package p1

func toNumber(str []rune) int {
	var result = 0
	var pow = 1

	for i := len(str) - 1; i >= 0; i-- {
		var num = str[i] - 48
		result += int(num) * pow
		pow *= 10
	}

	return result
}

type cursorFn func(stream []rune, char rune, eof bool) bool

func cursor(content []rune, fn cursorFn) {
	for i := 0; i < len(content); i++ {
		if !fn(content[:i], content[i], i < len(content)-1) {
			continue
		}

		content = content[i+1:]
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

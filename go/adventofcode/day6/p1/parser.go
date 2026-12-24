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

func parseLine(data *Data, list *Node, line []rune) {
	var id ID
	var cons = make([]ID, 0)
	var pos = 0
	var fake = make(Data)

	var number = func(str []rune) int {
		var num = toNumber(str)
		list.Register(&fake, []ID{num})
		return num
	}

	for i, char := range line {
		switch char {
		case '-':
			id = number(line[pos:i])
		case ',':
			cons = append(cons, number(line[pos:i]))
		default:
			continue
		}

		pos = i + 1
	}

	cons = append(cons, number(line[pos:]))

	var node = data.Add(id)

	node.Register(data, cons)
}

func parse(input []rune) (*Data, []ID) {
	var data = make(Data, 0)
	var list = NewNode(0)

	var pos = 0

	for i, char := range input {
		if char != '\n' {
			continue
		}

		parseLine(&data, list, input[pos:i])
		pos = i + 1
	}

	parseLine(&data, list, input[pos:])

	return &data, list.Con.AsIds()
}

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

func parseLine(data Data, line []rune) *Node {
	return nil
}

func parse(input []rune) (Data, []int) {
	var data = make(Data)
	var list = make([]int, 0)

	return data, list
}

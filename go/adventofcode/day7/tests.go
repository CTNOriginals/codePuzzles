package day7

import adventofcode "leetcode_submissions/adventofcode"

func inputStringer(input string) string {
	return "\n" + input + "\n"
}

var part1 = []adventofcode.TestCase{
	{
		Input: `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`,
		Expect:   1018513797,
		Stringer: inputStringer,
	},
}

var tests = adventofcode.TestParts{
	adventofcode.P1: part1,
	adventofcode.P2: []adventofcode.TestCase{
		{
			Input:  "",
			Expect: 0,
		},
	},
}

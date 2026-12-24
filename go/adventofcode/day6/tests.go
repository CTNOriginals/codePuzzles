package day6

import (
	"fmt"
	adventofcode "leetcode_submissions/adventofcode"
	"strings"
)

func inputStringer(input string) string {
	input = strings.ReplaceAll(input, "\n", "]) (")
	input = strings.ReplaceAll(input, "-", "[")
	return fmt.Sprintf("(%s])\n", input)
}

var part1 = []adventofcode.TestCase{
	{
		Input: `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`,
		Expect:   6,
		Stringer: inputStringer,
	},
	{
		Input: `6-9
3-4,8
1-5,8
7-4,2,5
4-1,6
9-3
2-6`,
		Expect:   4,
		Stringer: inputStringer,
	},
	{
		Input: `18-5,10,15
3-21,19
22-6,1
12-4
7-18,16
24-8,11
14-3
20-4,7
9-25,22
17-8,2
10-13
16-11,9
1-12
25-1,7,4
5-16,24
23-10
19-6,11,9
6-14
13-2,5
15-20,23
21-8,11
2-24`,
		Expect:   16,
		Stringer: inputStringer,
	},
	{
		Input: `30-9,21
8-31,46
47-35,15,29
19-7,36
2-39,41
34-16,1,22
49-28,11
27-16
14-37,49
33-10
40-19,13,24
5-44,14
25-33
21-48,11
46-12,5,37
4-48
18-33,15
42-30,14
36-4,24
3-45
28-17,5,41
13-32
7-21,29
37-20,26
31-12
1-43,30
23-49,6
15-38
45-9
41-10,23
11-42,35
22-27
38-29,13
6-47,18
20-12,3
39-25
48-1,19
9-34,26
44-8,17
16-45
32-24
35-23,7
10-39,6
29-40
26-3,42
17-2
43-22,4`,
		Expect:   11,
		Stringer: inputStringer,
	},
}

var tests = adventofcode.TestParts{
	adventofcode.P1: part1[0:1],
	adventofcode.P2: []adventofcode.TestCase{
		{
			Input:  "",
			Expect: 0,
		},
	},
}

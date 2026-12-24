package p1

type Data map[int]*Node

func (this *Data) Add(id ID) *Node {
	var _, exist = (*this)[id]

	if !exist {
		(*this)[id] = NewNode(id)
	}

	return (*this)[id]
}

package p1

type Conn []*Node

func (this Conn) AsIds() []ID {
	var list = make([]ID, len(this))

	for i, node := range this {
		list[i] = node.Id
	}

	return list
}

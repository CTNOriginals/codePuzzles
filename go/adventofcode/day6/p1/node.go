package p1

import (
	"fmt"
	"slices"
)

type ID = int

type Node struct {
	Id  int
	In  Conn
	Out Conn
}

func NewNode(id ID) *Node {
	return &Node{
		Id:  id,
		In:  make(Conn, 0),
		Out: make(Conn, 0),
	}
}

func (this Node) Contains(id ID) bool {
	for _, con := range this.Out {
		if con.Id == id {
			return true
		}
	}

	return false
}

func (this *Node) Register(data *Data, ids []ID) {
	for _, id := range ids {
		if this.Contains(id) || id == this.Id {
			continue
		}

		var con, exist = (*data)[id]

		if !exist {
			con = data.Add(id)
		}

		this.Out = append(this.Out, con)
	}
}

func (this Node) WalkOut(seen *[]ID, fn func(*Node)) {
	for _, con := range this.Out {
		if slices.Contains(*seen, con.Id) {
			continue
		}

		*seen = append(*seen, con.Id)
		fn(con)
		con.WalkOut(seen, fn)
	}
}

func (this Node) String() string {
	return fmt.Sprintf("%d: %v %v", this.Id, this.In.AsIds(), this.Out.AsIds())
}

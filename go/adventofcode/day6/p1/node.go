package p1

import "fmt"

type ID = int

type Node struct {
	Id  int
	Con Conn
}

func NewNode(id ID) *Node {
	return &Node{
		Id:  id,
		Con: make(Conn, 0),
	}
}

func (this Node) Contains(id ID) bool {
	for _, con := range this.Con {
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

		this.Con = append(this.Con, con)
	}
}

func (this Node) String() string {
	return fmt.Sprintf("%d: %v", this.Id, this.Con.AsIds())
}

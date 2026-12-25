package p1

import (
	"fmt"
	"slices"

	"codeberg.org/CTNOriginals/colorizer/ansicodes"
)

const EOT rune = 4

type Cursor struct {
	Content []rune
	Orig    int
	Pos     int
}

func NewCursor(content []rune) Cursor {
	return Cursor{
		Content: content,
	}
}

func (this Cursor) IsEOT() bool {
	return this.Pos == len(this.Content)
}

func (this *Cursor) Advance(amount int) {
	(*this).Pos += amount

	if this.Pos >= len(this.Content) {
		(*this).Pos = len(this.Content)
	}
}

func (this *Cursor) Backup(amount int) {
	(*this).Pos -= amount

	if this.Pos <= this.Orig {
		(*this).Pos = this.Orig
	}
}

func (this Cursor) Peek() rune {
	if this.IsEOT() {
		return EOT
	}

	return this.Content[this.Pos]
}

func (this Cursor) Stream() []rune {
	if this.IsEOT() {
		if this.Orig < this.Pos {
			return this.Content[this.Orig:]
		} else {
			return []rune{EOT}
		}
	}

	return this.Content[this.Orig:this.Pos]
}

func (this *Cursor) Read() rune {
	var char = this.Peek()

	if char != EOT {
		this.Advance(1)
	}

	return char
}

func (this *Cursor) Consume() []rune {
	var stream = this.Stream()
	(*this).Orig = this.Pos
	return stream
}

// Reads until fn returns false
func (this *Cursor) ReadFunc(fn func(char rune) bool) error {
	for fn(this.Peek()) {
		if this.Read() == EOT {
			return fmt.Errorf("End Of Transmission")
		}
	}

	return nil
}

func (this Cursor) String() string {
	var content = make([]rune, len(this.Content))
	copy(content, this.Content)

	var inverse = []rune(ansicodes.StyleReverse.Ansi())
	var dim = []rune(ansicodes.StyleDim.Ansi())
	var reset = []rune(ansicodes.StyleReset.Ansi())

	content = append(dim, content...)

	if this.IsEOT() {
		return string(content) + string(reset)
	}

	var offset = len(dim)

	content = slices.Insert(content, this.Orig+offset, reset...)
	offset += len(reset)
	content = slices.Insert(content, this.Orig+offset, inverse...)
	offset += len(inverse)
	content = slices.Insert(content, this.Pos+offset+1, reset...)

	return string(content)
}

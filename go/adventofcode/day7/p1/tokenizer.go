package p1

import (
	"fmt"
	"unicode"
)

type TokenHandler struct {
	Test    func(cursor Cursor) bool
	Process func(cursor *Cursor) []rune
}

var handlers = map[TokenType]TokenHandler{
	NONE: {
		Test: func(cursor Cursor) bool {
			var char = cursor.Peek()
			return unicode.IsSpace(char)
		},
		Process: func(cursor *Cursor) []rune {
			cursor.ReadFunc(func(char rune) bool {
				return unicode.IsSpace(char)
			})

			return nil
		},
	},
	IDENT: {
		Test: func(cursor Cursor) bool {
			var char = cursor.Peek()
			return char >= 'A' && char <= 'Z'
		},
		Process: func(cursor *Cursor) []rune {
			cursor.ReadFunc(func(char rune) bool {
				return !unicode.IsSpace(char)
			})

			return cursor.Stream()
		},
	},
}

func Tokenize(content []rune) TokenList {
	var tokens = make(TokenList, 0)
	var cursor = NewCursor(content)

	for !cursor.IsEOT() {
		var resolved = false
		for typ, handler := range handlers {
			if !handler.Test(cursor) {
				continue
			} else {
				resolved = true
			}

			var stream = handler.Process(&cursor)

			cursor.Consume()

			if stream == nil {
				continue
			}

			tokens.Push(Token{
				Typ:     typ,
				Content: stream,
			})
		}

		if !resolved {
			fmt.Printf(
				"Unable to resolve current position (%d:%d) '%s', breaking!\n%s\n",
				cursor.Orig,
				cursor.Pos,
				string(cursor.Peek()),
				cursor,
			)
			break
		}
	}

	return tokens
}

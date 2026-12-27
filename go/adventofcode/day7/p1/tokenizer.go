package p1

import (
	"fmt"
	"unicode"
)

type TokenHandler struct {
	Test    func(cursor Cursor) bool
	Process func(cursor *Cursor) []rune
}

func untilNextSpace(cursor *Cursor) []rune {
	cursor.ReadFunc(func(char rune) bool {
		return !unicode.IsSpace(char)
	})

	return cursor.Stream()
}

func wordHandler(char rune) TokenHandler {
	return TokenHandler{
		Test: func(cursor Cursor) bool {
			return cursor.Peek() == char
		},
		Process: untilNextSpace,
	}
}

var handlers = map[TokenType]TokenHandler{
	NONE: {
		Test: func(cursor Cursor) bool {
			var char = cursor.Peek()
			return char == ' ' || char == '\t'
		},
		Process: func(cursor *Cursor) []rune {
			cursor.ReadFunc(func(char rune) bool {
				return char == ' ' || char == '\t'
			})

			return nil
		},
	},
	EOL: {
		Test: func(cursor Cursor) bool {
			var char = cursor.Peek()
			return char == '\n' || char == '\r'
		},
		Process: func(cursor *Cursor) []rune {
			cursor.ReadFunc(func(char rune) bool {
				return char == '\n' || char == '\r'
			})

			return cursor.Stream()
		},
	},

	IDENT: {
		Test: func(cursor Cursor) bool {
			var char = cursor.Peek()
			return char >= 'A' && char <= 'Z'
		},
		Process: untilNextSpace,
	},
	PLUS: {
		Test: func(cursor Cursor) bool {
			return cursor.Peek() == '+'
		},
		Process: func(cursor *Cursor) []rune {
			cursor.Read()
			return cursor.Stream()
		},
	},
	MINUS: {
		Test: func(cursor Cursor) bool {
			return cursor.Peek() == '-'
		},
		Process: func(cursor *Cursor) []rune {
			cursor.Read()
			return cursor.Stream()
		},
	},
	VALUE: {
		Test: func(cursor Cursor) bool {
			var char = cursor.Peek()
			return char >= '0' && char <= '9'
		},
		Process: func(cursor *Cursor) []rune {
			cursor.ReadFunc(func(char rune) bool {
				return unicode.IsNumber(char)
			})

			return cursor.Stream()
		},
	},
	SEPERATOR: {
		Test: func(cursor Cursor) bool {
			return cursor.Peek() == ','
		},
		Process: func(cursor *Cursor) []rune {
			cursor.Read()
			return cursor.Stream()
		},
	},
	ASSIGN:  wordHandler('i'),
	AT:      wordHandler('a'),
	BETWEEN: wordHandler('b'),
	AND:     wordHandler('a'),
	FROM:    wordHandler('f'),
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

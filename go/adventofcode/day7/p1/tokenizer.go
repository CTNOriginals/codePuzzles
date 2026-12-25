package p1

type TokenHandler struct {
	Test    func(cursor Cursor) bool
	Process func(cursor *Cursor) []rune
}

var handlers = map[TokenType]TokenHandler{
	IDENT: {
		Test: func(cursor Cursor) bool {
			var char = cursor.Peek()
			return char >= 'A' && char <= 'Z'
		},
		Process: func(cursor *Cursor) []rune {
			cursor.ReadFunc(func(char rune) bool {
				return char != ' '
			})

			return cursor.Stream()
		},
	},
}

func Tokenize(content []rune) TokenList {
	var tokens = make(TokenList, 0)
	var cursor = NewCursor(content)

	for !cursor.IsEOT() {
		for typ, handler := range handlers {
			if !handler.Test(cursor) {
				continue
			}

			var stream = handler.Process(&cursor)
			tokens.Push(Token{
				Typ:     typ,
				Content: stream,
			})
		}
	}

	return tokens
}

package p1

type TokenType int

const (
	TEXT TokenType = iota
	IDENT
	DIRECTION
	CONTEXT
	VALUE
	PLUS
	MINUS
	SEPERATOR
	EOL
	EOF
)

type Token struct {
	Typ     TokenType
	Line    int
	Pos     int
	Content string
}

type TokenList []Token

package p1

type TokenType int

const (
	NONE TokenType = iota

	IDENT
	ASSIGN

	AT
	BETWEEN
	AND
	FROM

	VALUE
	PLUS
	MINUS
	SEPERATOR

	EOL
	EOF
)

var TokenTypeOrder = []TokenType{
	NONE,

	EOF,
	EOL,

	IDENT,
	ASSIGN,

	AT,
	BETWEEN,
	AND,
	FROM,

	PLUS,
	MINUS,

	VALUE,
	SEPERATOR,
}

type Token struct {
	Typ     TokenType
	Content []rune
}

type TokenList []Token

func (this *TokenList) Push(token Token) {
	*this = append(*this, token)
}

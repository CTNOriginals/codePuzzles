package p1

import (
	"fmt"
	"strings"
)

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

var TokenTypeStrings = map[TokenType]string{
	NONE:      "NONE",
	IDENT:     "IDENT",
	ASSIGN:    "ASSIGN",
	AT:        "AT",
	BETWEEN:   "BETWEEN",
	AND:       "AND",
	FROM:      "FROM",
	VALUE:     "VALUE",
	PLUS:      "PLUS",
	MINUS:     "MINUS",
	SEPERATOR: "SEPERATOR",
	EOL:       "EOL",
	EOF:       "EOF",
}

type Token struct {
	Typ     TokenType
	Content []rune
}

type TokenList []Token

func (this *TokenList) Push(token Token) {
	*this = append(*this, token)
}

func (this TokenList) String() string {
	var builder strings.Builder

	for i, token := range this {
		if i > 0 {
			builder.WriteRune('\n')
		}

		fmt.Fprintf(&builder, "%s: %#v", TokenTypeStrings[token.Typ], string(token.Content))
	}

	return builder.String()
}

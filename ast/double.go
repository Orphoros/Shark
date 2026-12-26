package ast

import (
	"shark/token"
)

type DoubleLiteral struct {
	Token token.Token
	Value float64
}

func (dl *DoubleLiteral) expressionNode() {}

func (dl *DoubleLiteral) TokenPos() token.Position { return dl.Token.Pos }

func (dl *DoubleLiteral) TokenLiteral() string { return dl.Token.Literal }

func (dl *DoubleLiteral) String() string { return dl.Token.Literal }

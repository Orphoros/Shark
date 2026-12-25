package ast

import (
	"bytes"
	"shark/token"
	"shark/types"
)

type TypeDefinition struct {
	Token    token.Token
	Name     string
	BaseType types.ISharkType
}

func (td *TypeDefinition) statementNode()           {}
func (td *TypeDefinition) TokenPos() token.Position { return td.Token.Pos }
func (td *TypeDefinition) TokenLiteral() string     { return td.Token.Literal }

func (td *TypeDefinition) String() string {
	var out bytes.Buffer
	out.WriteString("type ")
	out.WriteString(td.Name)
	out.WriteString(" ")
	out.WriteString(td.BaseType.SharkTypeString())
	out.WriteString(";")
	return out.String()
}

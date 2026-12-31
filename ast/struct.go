package ast

import (
	"shark/token"
	"shark/types"
	"strings"
)

type StructField struct {
	Token    token.Token
	Name     string
	Type     types.ISharkType
	Mutable  bool
	Optional bool
	Default  Expression
}

type StructDefinition struct {
	Token  token.Token
	Name   string
	Fields []StructField
}

func (*StructDefinition) statementNode()             {}
func (s *StructDefinition) TokenLiteral() string     { return s.Token.Literal }
func (s *StructDefinition) TokenPos() token.Position { return s.Token.Pos }
func (s *StructDefinition) String() string {
	fields := make([]string, 0, len(s.Fields))
	for _, f := range s.Fields {
		part := f.Name
		if f.Mutable {
			part = "mut " + part
		}
		if f.Type != nil {
			part += ":" + f.Type.SharkTypeString()
		}
		if f.Optional {
			part += "?"
		}
		if f.Default != nil {
			part += " = " + f.Default.String()
		}
		fields = append(fields, part)
	}
	return "type " + s.Name + " struct<" + strings.Join(fields, ",") + ">;"
}

type StructLiteral struct {
	Token  token.Token
	Values []Expression
}

func (*StructLiteral) expressionNode()            {}
func (s *StructLiteral) TokenLiteral() string     { return s.Token.Literal }
func (s *StructLiteral) TokenPos() token.Position { return s.Token.Pos }
func (s *StructLiteral) String() string {
	values := make([]string, len(s.Values))
	for i, v := range s.Values {
		if v != nil {
			values[i] = v.String()
		}
	}
	return "{" + strings.Join(values, ", ") + "}"
}

type MemberExpression struct {
	Token token.Token
	Left  Expression
	Field token.Token
}

func (*MemberExpression) expressionNode()            {}
func (m *MemberExpression) TokenLiteral() string     { return m.Token.Literal }
func (m *MemberExpression) TokenPos() token.Position { return m.Token.Pos }
func (m *MemberExpression) String() string {
	return "(" + m.Left.String() + "." + m.Field.Literal + ")"
}

// ThisExpression is not an assignable identifier.
type ThisExpression struct{ Token token.Token }

func (*ThisExpression) expressionNode()            {}
func (s *ThisExpression) TokenLiteral() string     { return s.Token.Literal }
func (s *ThisExpression) TokenPos() token.Position { return s.Token.Pos }
func (s *ThisExpression) String() string           { return s.Token.Literal }

package lsp

import (
	"shark/compiler"
	"shark/types"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func hover(context *glsp.Context, params *protocol.HoverParams) (*protocol.Hover, error) {
	content, err := documentSource(params.TextDocument.URI)
	if err != nil {
		return nil, err
	}
	return hoverForSource(content, params.Position)
}

func hoverForSource(content string, position protocol.Position) (*protocol.Hover, error) {
	sym, ok := symbolAtSource(content, position)
	if !ok || sym.ObjType == nil {
		return nil, nil
	}

	var value string

	switch sym.Scope {
	case compiler.MemberScope:
		value = "**Shark Struct Member**\n```shark\n"
		if sym.Mutable {
			value += "mut "
		}
		value += sym.Name + " : " + types.SharkDisplayType(sym.ObjType) + "\n```"
	case compiler.BuiltinScope:
		value = "**Shark Function (_builtin_)**\n```shark\n" + sym.Name + "(...args)"
		value += " : " + types.SharkDisplayType(sym.ObjType)
		value += "\n```"
	case compiler.GlobalScope:
		value = "**Shark Identifier (_global expression_)**\n```shark\n"
		if sym.VariadicType {
			value += "var "
		} else {
			value += "let "
		}
		if sym.Mutable {
			value += "mut "
		}
		value += sym.Name + " : " + types.SharkDisplayType(sym.ObjType) + "\n```"
	case compiler.LocalScope:
		value = "**Shark Identifier (_local expression_)**\n```shark\n"
		if sym.VariadicType {
			value += "var "
		} else {
			value += "let "
		}

		if sym.Mutable {
			value += "mut "
		}

		value += sym.Name + " : " + types.SharkDisplayType(sym.ObjType) + "\n```"
	}

	var doc string
	if sym.Scope == compiler.MemberScope {
		doc = memberDocumentationFor(content, sym.Pos)
	} else {
		doc = documentationFor(content, sym.Pos)
	}
	if doc != "" {
		value += "\n\n" + doc
	}

	return &protocol.Hover{
		Contents: &protocol.MarkupContent{
			Kind:  protocol.MarkupKindMarkdown,
			Value: value,
		},
	}, nil
}

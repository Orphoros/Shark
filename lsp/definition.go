package lsp

import (
	"shark/compiler"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func definition(context *glsp.Context, params *protocol.DefinitionParams) (any, error) {
	content, err := documentSource(params.TextDocument.URI)
	if err != nil {
		return nil, err
	}
	sym, ok := symbolAtSource(content, params.Position)
	if ok && sym.Scope != compiler.BuiltinScope && sym.Pos != nil {
		return &protocol.Location{
			URI:   params.TextDocument.URI,
			Range: sourceRange(content, *sym.Pos),
		}, nil
	} else {
		return nil, nil
	}
}

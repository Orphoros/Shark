package lsp

import (
	"fmt"
	"shark/compiler"
	"shark/exception"
	"shark/internal"
	"shark/lexer"
	"shark/parser"
	"shark/token"
	"strings"
	"sync"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

type documentSnapshot struct {
	text    string
	version int64
}

var documentMu sync.Mutex
var documents = map[protocol.DocumentUri]documentSnapshot{}

func documentSource(uri protocol.DocumentUri) (string, error) {
	documentMu.Lock()
	doc, ok := documents[uri]
	documentMu.Unlock()
	if ok {
		return doc.text, nil
	}
	path, err := internal.GetFilePathFromURI(uri)
	if err != nil {
		return "", err
	}
	data, err := internal.ReadFile(*path)
	return string(data), err
}

func didOpen(context *glsp.Context, params *protocol.DidOpenTextDocumentParams) error {
	documentMu.Lock()
	defer documentMu.Unlock()
	doc := params.TextDocument
	documents[doc.URI] = documentSnapshot{doc.Text, int64(doc.Version)}
	publishDocumentDiagnostics(context, doc.URI, doc.Text, int64(doc.Version))
	return nil
}

func didChange(context *glsp.Context, params *protocol.DidChangeTextDocumentParams) error {
	documentMu.Lock()
	defer documentMu.Unlock()
	uri, version := params.TextDocument.URI, int64(params.TextDocument.Version)
	if previous, ok := documents[uri]; ok && version <= previous.version {
		return nil
	}
	for _, change := range params.ContentChanges {
		switch change := change.(type) {
		case protocol.TextDocumentContentChangeEventWhole:
			documents[uri] = documentSnapshot{change.Text, version}
		default:
			return fmt.Errorf("Shark requires full document synchronization")
		}
	}
	if doc, ok := documents[uri]; ok {
		publishDocumentDiagnostics(context, uri, doc.text, doc.version)
	}
	return nil
}

func didClose(context *glsp.Context, params *protocol.DidCloseTextDocumentParams) error {
	documentMu.Lock()
	defer documentMu.Unlock()
	delete(documents, params.TextDocument.URI)
	context.Notify("textDocument/publishDiagnostics", protocol.PublishDiagnosticsParams{URI: params.TextDocument.URI, Diagnostics: []protocol.Diagnostic{}})
	return nil
}

func publishDocumentDiagnostics(context *glsp.Context, uri protocol.DocumentUri, content string, version int64) {
	v := protocol.UInteger(version)
	context.Notify("textDocument/publishDiagnostics", protocol.PublishDiagnosticsParams{URI: uri, Version: &v, Diagnostics: sourceDiagnostics(content)})
}

func sourceLines(content string) []string {
	return strings.Split(strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\r", "\n"), "\n")
}

// Shark uses one-based rune columns; LSP 3.16 uses zero-based UTF-16 columns.
func sourcePosition(lines []string, line, col int) protocol.Position {
	line = max(1, min(line, len(lines)))
	runes := []rune(lines[line-1])
	col = max(0, min(col-1, len(runes)))
	var units uint32
	for _, r := range runes[:col] {
		units++
		if r > 0xffff {
			units++
		}
	}
	return protocol.Position{Line: uint32(line - 1), Character: units}
}

func sourceRange(content string, pos token.Position) protocol.Range {
	lines := sourceLines(content)
	start := sourcePosition(lines, pos.Line, pos.ColFrom)
	end := sourcePosition(lines, max(pos.Line, pos.LineTo), pos.ColTo)
	if end.Line < start.Line || (end.Line == start.Line && end.Character <= start.Character) {
		end = sourcePosition(lines, pos.Line, pos.ColFrom+1)
	}
	return protocol.Range{Start: start, End: end}
}

func sourceDiagnostics(content string) (result []protocol.Diagnostic) {
	defer func() {
		if recover() != nil {
			source := "shark"
			severity := protocol.DiagnosticSeverity(1)
			result = append(result, protocol.Diagnostic{Source: &source, Severity: &severity, Message: "Internal Shark compiler error while analyzing this document"})
		}
	}()
	p := parser.New(lexer.New(&content))
	program := p.ParseProgram()
	result = []protocol.Diagnostic{}
	add := func(err exception.SharkError) {
		source := "shark"
		severity := protocol.DiagnosticSeverity(1)
		if len(err.ErrCause) == 0 {
			result = append(result, protocol.Diagnostic{Source: &source, Severity: &severity, Message: err.ErrMsg})
		}
		for _, cause := range err.ErrCause {
			message := fmt.Sprintf("%s: %s", err.ErrMsg, cause.CauseMsg)
			result = append(result, protocol.Diagnostic{Range: sourceRange(content, cause.Pos), Source: &source, Severity: &severity, Message: message})
		}
	}
	for _, err := range p.Errors() {
		add(err)
	}
	if len(p.Errors()) == 0 {
		if err, _ := compiler.New().Compile(program); err != nil {
			add(*err)
		}
	}
	return result
}

func symbolAtSource(content string, position protocol.Position) (compiler.Symbol, bool) {
	l := lexer.New(&content)
	var ident, previous token.Token
	for t := l.NextToken(); t.Type != token.EOF; previous, t = t, l.NextToken() {
		if t.Type != token.IDENT {
			continue
		}
		r := sourceRange(content, t.Pos)
		if position.Line == r.Start.Line && position.Character >= r.Start.Character && position.Character < r.End.Character {
			ident = t
			break
		}
	}
	if ident.Literal == "" {
		return compiler.Symbol{}, false
	}
	p := parser.New(lexer.New(&content))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		return compiler.Symbol{}, false
	}
	member := previous.Type == token.DOT
	c := compiler.New(ident.Pos)
	if member {
		c = compiler.New()
	}
	if sym, ok := c.CompileForMember(program, ident.Pos); ok || member {
		return sym, ok
	}
	return c.GetSymbolTable().FindIdent(ident.Literal)
}

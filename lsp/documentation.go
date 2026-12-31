package lsp

import (
	"shark/lexer"
	"shark/token"
	"strings"
)

type commentSpan struct {
	start, end int
	text       string
	block      bool
}

// Scan actual comment delimiters, ignoring delimiters inside quoted strings.
func sourceComments(content string) []commentSpan {
	var result []commentSpan
	for i := 0; i < len(content); {
		switch {
		case content[i] == '"':
			i++
			for i < len(content) {
				if content[i] == '\\' && i+1 < len(content) {
					i += 2
					continue
				}
				i++
				if content[i-1] == '"' {
					break
				}
			}
		case strings.HasPrefix(content[i:], "//"):
			start := i
			for i < len(content) && content[i] != '\n' {
				i++
			}
			result = append(result, commentSpan{start, i, strings.TrimSpace(content[start+2 : i]), false})
		case strings.HasPrefix(content[i:], "/*"):
			start := i
			end := strings.Index(content[i+2:], "*/")
			if end < 0 {
				return result
			}
			i += end + 4
			result = append(result, commentSpan{start, i, blockDocumentation(content[start+2 : i-2]), true})
		default:
			i++
		}
	}
	return result
}

func blockDocumentation(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "*") {
			line = strings.TrimPrefix(line, "*")
			line = strings.TrimPrefix(line, " ")
		}
		lines[i] = line
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func documentationFor(content string, pos *token.Position) string {
	if pos == nil {
		return ""
	}
	content = strings.Join(sourceLines(content), "\n")
	l := lexer.New(&content)
	var declarationLine, declarationCol int
	var pending, pendingCol int
	var tuple bool
	for t := l.NextToken(); t.Type != token.EOF; t = l.NextToken() {
		switch t.Type {
		case token.LET, token.VAR:
			pending, pendingCol, tuple = t.Pos.Line, t.Pos.ColFrom, false
		case token.MUTABLE:
		case token.LPAREN:
			if pending != 0 {
				tuple = true
			}
		case token.IDENT:
			if t.Pos.Line == pos.Line && t.Pos.ColFrom == pos.ColFrom {
				declarationLine, declarationCol = pending, pendingCol
			}
			if !tuple {
				pending = 0
			}
		case token.COMMA:
			if !tuple {
				pending = 0
			}
		default:
			pending, tuple = 0, false
		}
		if declarationLine != 0 {
			break
		}
		if t.Pos.Line > pos.Line {
			break
		}
	}
	if declarationLine <= 1 {
		return ""
	}
	lines := strings.Split(content, "\n")
	if declarationLine > len(lines) {
		return ""
	}
	runes := []rune(lines[declarationLine-1])
	if declarationCol < 1 || declarationCol > len(runes)+1 || strings.TrimSpace(string(runes[:declarationCol-1])) != "" {
		return ""
	}
	return documentationAbove(content, declarationLine)
}

func memberDocumentationFor(content string, pos *token.Position) string {
	if pos == nil {
		return ""
	}
	lines := sourceLines(content)
	if pos.Line <= 1 || pos.Line > len(lines) {
		return ""
	}
	runes := []rune(lines[pos.Line-1])
	if pos.ColFrom < 1 || pos.ColFrom > len(runes)+1 {
		return ""
	}
	prefix := strings.TrimSpace(string(runes[:pos.ColFrom-1]))
	if prefix != "" && prefix != "mut" {
		return ""
	}
	return documentationAbove(strings.Join(lines, "\n"), pos.Line)
}

func documentationAbove(content string, declarationLine int) string {
	lines := strings.Split(content, "\n")
	if declarationLine <= 1 || declarationLine > len(lines) {
		return ""
	}
	end := 0
	for _, line := range lines[:declarationLine-1] {
		end += len(line) + 1
	}
	comments := sourceComments(content)
	var docs []string
	for i := len(comments) - 1; i >= 0; i-- {
		span := comments[i]
		if span.end > end {
			continue
		}
		gap := content[span.end:end]
		if strings.TrimSpace(gap) != "" || strings.Count(gap, "\n") != 1 {
			break
		}
		lineStart := strings.LastIndex(content[:span.start], "\n") + 1
		if strings.TrimSpace(content[lineStart:span.start]) != "" {
			break
		}
		if len(docs) > 0 && span.block {
			break
		}
		docs = append(docs, span.text)
		if span.block {
			break
		}
		end = lineStart
	}
	for i, j := 0, len(docs)-1; i < j; i, j = i+1, j-1 {
		docs[i], docs[j] = docs[j], docs[i]
	}
	return strings.Join(docs, "\n")
}

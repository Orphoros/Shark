package parser

import (
	"shark/ast"
	"shark/exception"
	"shark/token"
	"shark/types"
)

func (p *Parser) parseStructDefinition(start token.Token, name string) ast.Statement {
	def := &ast.StructDefinition{Token: start, Name: name}
	if !p.expectPeek(token.LT) {
		return nil
	}
	for !p.peekTokenIs(token.GT) {
		p.nextToken()
		field := ast.StructField{}
		if p.curTokenIs(token.MUTABLE) {
			field.Mutable = true
			p.nextToken()
		}
		if !p.curTokenIs(token.IDENT) {
			p.errors = append(p.errors, newSharkError(exception.SharkErrorIdentifierExpected, p.curToken.Literal,
				"Use a field name", exception.NewSharkErrorCause("Expected struct field identifier", p.curToken.Pos)))
			return nil
		}
		field.Token, field.Name = p.curToken, p.curToken.Literal
		if p.peekTokenIs(token.COLON) {
			p.nextToken()
			p.nextToken()
			field.Type = p.parseType()
			if field.Type == nil {
				return nil
			}
			if opt, ok := field.Type.(types.TSharkOptional); ok {
				field.Optional, field.Type = true, opt.Type
			}
		} else if p.peekTokenIs(token.QUESTION) {
			p.nextToken()
			field.Optional = true
		}
		if p.peekTokenIs(token.ASSIGN) {
			p.nextToken()
			p.nextToken()
			old := p.structDefault
			p.structDefault = true
			field.Default = p.parseExpression(LOWEST)
			p.structDefault = old
			if field.Default == nil {
				return nil
			}
		}
		def.Fields = append(def.Fields, field)
		if p.peekTokenIs(token.GT) {
			break
		}
		if !p.expectPeek(token.COMMA) {
			return nil
		}
	}
	if !p.expectPeek(token.GT) || !p.expectPeek(token.SEMICOLON) {
		return nil
	}
	return def
}

func (p *Parser) atStructDefaultEnd() bool {
	if !p.structDefault || !p.peekTokenIs(token.GT) {
		return false
	}
	lookahead := *p.l
	t := lookahead.NextToken().Type
	return t == token.SEMICOLON || t == token.EOF
}

func (p *Parser) parsePositionalStruct(start token.Token, first ast.Expression) ast.Expression {
	lit := &ast.StructLiteral{Token: start, Values: []ast.Expression{first}}
	for !p.peekTokenIs(token.RBRACE) {
		if !p.expectPeek(token.COMMA) {
			return nil
		}
		if p.peekTokenIs(token.RBRACE) {
			break
		}
		p.nextToken()
		value := p.parseExpression(LOWEST)
		if value == nil {
			return nil
		}
		lit.Values = append(lit.Values, value)
	}
	if !p.expectPeek(token.RBRACE) {
		return nil
	}
	return lit
}

func (p *Parser) parseMemberExpression(left ast.Expression) ast.Expression {
	member := &ast.MemberExpression{Token: p.curToken, Left: left}
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	member.Field = p.curToken
	return member
}

func (p *Parser) parseThisExpression() ast.Expression {
	return &ast.ThisExpression{Token: p.curToken}
}

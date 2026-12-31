package parser

import (
	"shark/ast"
	"shark/exception"
	"shark/token"
)

func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case token.LET, token.VAR:
		if p.peekTokenIs(token.LPAREN) {
			return p.parseTupleDestructuring()
		}
		return p.parseLetStatement()
	case token.RETURN:
		return p.parseReturnStatement()
	case token.WHILE:
		return p.parseWhileStatement()
	case token.TYPE:
		return p.parseTypeDefinitionStatement()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseTypeDefinitionStatement() ast.Statement {
	stmt := &ast.TypeDefinition{Token: p.curToken}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	stmt.Name = p.curToken.Literal
	if p.peekTokenIs(token.STRUCT) {
		p.nextToken()
		return p.parseStructDefinition(stmt.Token, stmt.Name)
	}

	p.nextToken()
	stmt.BaseType = p.parseType()

	if !p.expectPeek(token.SEMICOLON) {
		return nil
	}

	return stmt
}

func (p *Parser) parseExpressionStatement() *ast.ExpressionStatement {
	stmt := &ast.ExpressionStatement{Token: p.curToken}

	stmt.Expression = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt

}

func (p *Parser) parseReturnStatement() *ast.ReturnStatement {
	stmt := &ast.ReturnStatement{Token: p.curToken}

	p.nextToken()
	// TODO: Support no value return
	stmt.ReturnValue = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseLetStatement() *ast.LetStatement {
	variadicType := false
	mutable := false

	if p.curTokenIs(token.VAR) {
		variadicType = true
	}

	stmt := &ast.LetStatement{Token: p.curToken}

	// check if mutable for let statement
	if !variadicType && p.peekTokenIs(token.MUTABLE) {
		mutable = true
		p.nextToken()
	}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal, Mutable: mutable, IsVariadic: variadicType}

	if p.peekTokenIs(token.COLON) && variadicType {
		p.errors = append(p.errors, newSharkError(exception.SharkErrorTypeSyntax, p.curToken.Literal,
			"Use 'let' instead of 'var' or remove the type definition",
			exception.NewSharkErrorCause("variadic type cannot have a defined type", p.curToken.Pos),
		))
	}

	if p.peekTokenIs(token.COLON) {
		p.nextToken()
		p.nextToken()
		stmt.Name.DefinedType = p.parseType()
	}

	if !p.expectPeek(token.ASSIGN) {
		return nil
	}

	p.nextToken()

	stmt.Value = p.parseExpression(LOWEST)

	if stmt.Value == nil {
		return nil
	}

	if fl, ok := stmt.Value.(*ast.FunctionLiteral); ok {
		fl.Name = stmt.Name.Value
		fl.Token.Pos = stmt.Name.Token.Pos
	}

	if p.peekTokenIs(token.SEMICOLON) {

		p.nextToken()

	}

	return stmt
}

func (p *Parser) parseWhileStatement() *ast.WhileStatement {
	stmt := &ast.WhileStatement{Token: p.curToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	p.nextToken()

	stmt.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	stmt.Body = p.parseBlockStatement()

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseTupleDestructuring() *ast.TupleDeconstruction {
	variadicType := false

	if p.curTokenIs(token.VAR) {
		variadicType = true

	}

	stmt := &ast.TupleDeconstruction{Token: p.curToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	if variadicType && !p.expectPeek(token.IDENT) {
		return nil
	} else if !variadicType {
		p.nextToken()
	}

	stmt.Names = p.parseIdentifierList(variadicType)
	if len(stmt.Names) == 0 {
		return nil
	}

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	if !p.expectPeek(token.ASSIGN) {
		return nil
	}

	p.nextToken()
	stmt.Value = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseIdentifierList(variadicType bool) []*ast.Identifier {
	var identifiers []*ast.Identifier
	mutable := false

	if p.curTokenIs(token.MUTABLE) {
		mutable = true
		p.nextToken()
	}

	if !p.curTokenIs(token.IDENT) {
		p.errors = append(p.errors, newSharkError(exception.SharkErrorIdentifierExpected, p.curToken.Literal,
			"Use an identifier in tuple deconstruction",
			exception.NewSharkErrorCause("Expected identifier", p.curToken.Pos),
		))
		return nil
	}
	ident := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal, Mutable: mutable, IsVariadic: variadicType}
	identifiers = append(identifiers, ident)

	for p.peekTokenIs(token.COMMA) {
		p.nextToken()

		if variadicType && !p.expectPeek(token.IDENT) {
			return nil
		} else if !variadicType {
			p.nextToken()
		}

		mutable = false
		if p.curTokenIs(token.MUTABLE) {
			mutable = true
			p.nextToken()
		}
		if !p.curTokenIs(token.IDENT) {
			p.errors = append(p.errors, newSharkError(exception.SharkErrorIdentifierExpected, p.curToken.Literal,
				"Use an identifier in tuple deconstruction",
				exception.NewSharkErrorCause("Expected identifier", p.curToken.Pos),
			))
			return nil
		}
		ident := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal, Mutable: mutable, IsVariadic: variadicType}
		identifiers = append(identifiers, ident)
	}

	return identifiers
}

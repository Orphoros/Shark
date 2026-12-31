package lexer

import (
	"shark/token"
	"testing"
)

func TestNextToken(t *testing.T) {
	t.Run("should tokenize individual tokens", func(t *testing.T) {
		input := `=+(){},;`
		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
		}{
			{token.ASSIGN, "="},
			{token.PLUS, "+"},
			{token.LPAREN, "("},
			{token.RPAREN, ")"},
			{token.LBRACE, "{"},
			{token.RBRACE, "}"},
			{token.COMMA, ","},
			{token.SEMICOLON, ";"},
			{token.EOF, ""},
		}
		l := New(&input)

		for i, tt := range tests {
			tok := l.NextToken()

			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}

			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
		}
	})

	t.Run("should tokenize identifiers", func(t *testing.T) {
		input := `let five = 5;
let mut ten: i64 = 10;

let add = (x, y) => {
	x + y;
};

let result = add(five, ten);

!-/5*;

5 < 10 > 5;

if (5 < 10) {
	return true;
} else {
	return false;
}

10 == 10;

10 != 9;

"foobar"

"foo bar"

[1, 2];

{"foo": "bar"}

true && false || true;

2 ** 4;

3 >= 2;
2 <= 1;

i++;
i--;
++i;
--i;
a = 1;
a += 1;
a -= 1;
a *= 1;
a /= 1;
while (true) { let a = 1; }
1..10;
...a;
`

		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
		}{
			{token.LET, "let"},
			{token.IDENT, "five"},
			{token.ASSIGN, "="},
			{token.INT, "5"},
			{token.SEMICOLON, ";"},
			{token.LET, "let"},
			{token.MUTABLE, "mut"},
			{token.IDENT, "ten"},
			{token.COLON, ":"},
			{token.T_I64, "i64"},
			{token.ASSIGN, "="},
			{token.INT, "10"},
			{token.SEMICOLON, ";"},
			{token.LET, "let"},
			{token.IDENT, "add"},
			{token.ASSIGN, "="},
			{token.LPAREN, "("},
			{token.IDENT, "x"},
			{token.COMMA, ","},
			{token.IDENT, "y"},
			{token.RPAREN, ")"},
			{token.ARROW, "=>"},
			{token.LBRACE, "{"},
			{token.IDENT, "x"},
			{token.PLUS, "+"},
			{token.IDENT, "y"},
			{token.SEMICOLON, ";"},
			{token.RBRACE, "}"},
			{token.SEMICOLON, ";"},
			{token.LET, "let"},
			{token.IDENT, "result"},
			{token.ASSIGN, "="},
			{token.IDENT, "add"},
			{token.LPAREN, "("},
			{token.IDENT, "five"},
			{token.COMMA, ","},
			{token.IDENT, "ten"},
			{token.RPAREN, ")"},
			{token.SEMICOLON, ";"},
			{token.BANG, "!"},
			{token.MINUS, "-"},
			{token.SLASH, "/"},
			{token.INT, "5"},
			{token.ASTERISK, "*"},
			{token.SEMICOLON, ";"},
			{token.INT, "5"},
			{token.LT, "<"},
			{token.INT, "10"},
			{token.GT, ">"},
			{token.INT, "5"},
			{token.SEMICOLON, ";"},
			{token.IF, "if"},
			{token.LPAREN, "("},
			{token.INT, "5"},
			{token.LT, "<"},
			{token.INT, "10"},
			{token.RPAREN, ")"},
			{token.LBRACE, "{"},
			{token.RETURN, "return"},
			{token.TRUE, "true"},
			{token.SEMICOLON, ";"},
			{token.RBRACE, "}"},
			{token.ELSE, "else"},
			{token.LBRACE, "{"},
			{token.RETURN, "return"},
			{token.FALSE, "false"},
			{token.SEMICOLON, ";"},
			{token.RBRACE, "}"},
			{token.INT, "10"},
			{token.EQ, "=="},
			{token.INT, "10"},
			{token.SEMICOLON, ";"},
			{token.INT, "10"},
			{token.NOT_EQ, "!="},
			{token.INT, "9"},
			{token.SEMICOLON, ";"},
			{token.STRING, "foobar"},
			{token.STRING, "foo bar"},
			{token.LBRACKET, "["},
			{token.INT, "1"},
			{token.COMMA, ","},
			{token.INT, "2"},
			{token.RBRACKET, "]"},
			{token.SEMICOLON, ";"},
			{token.LBRACE, "{"},
			{token.STRING, "foo"},
			{token.COLON, ":"},
			{token.STRING, "bar"},
			{token.RBRACE, "}"},
			{token.TRUE, "true"},
			{token.AND, "&&"},
			{token.FALSE, "false"},
			{token.OR, "||"},
			{token.TRUE, "true"},
			{token.SEMICOLON, ";"},
			{token.INT, "2"},
			{token.POW, "**"},
			{token.INT, "4"},
			{token.SEMICOLON, ";"},
			{token.INT, "3"},
			{token.GTE, ">="},
			{token.INT, "2"},
			{token.SEMICOLON, ";"},
			{token.INT, "2"},
			{token.LTE, "<="},
			{token.INT, "1"},
			{token.SEMICOLON, ";"},
			{token.IDENT, "i"},
			{token.PLUS_PLUS, "++"},
			{token.SEMICOLON, ";"},
			{token.IDENT, "i"},
			{token.MINUS_MINUS, "--"},
			{token.SEMICOLON, ";"},
			{token.PLUS_PLUS, "++"},
			{token.IDENT, "i"},
			{token.SEMICOLON, ";"},
			{token.MINUS_MINUS, "--"},
			{token.IDENT, "i"},
			{token.SEMICOLON, ";"},
			{token.IDENT, "a"},
			{token.ASSIGN, "="},
			{token.INT, "1"},
			{token.SEMICOLON, ";"},
			{token.IDENT, "a"},
			{token.PLUS_EQ, "+="},
			{token.INT, "1"},
			{token.SEMICOLON, ";"},
			{token.IDENT, "a"},
			{token.MIN_EQ, "-="},
			{token.INT, "1"},
			{token.SEMICOLON, ";"},
			{token.IDENT, "a"},
			{token.MUL_EQ, "*="},
			{token.INT, "1"},
			{token.SEMICOLON, ";"},
			{token.IDENT, "a"},
			{token.DIV_EQ, "/="},
			{token.INT, "1"},
			{token.SEMICOLON, ";"},
			{token.WHILE, "while"},
			{token.LPAREN, "("},
			{token.TRUE, "true"},
			{token.RPAREN, ")"},
			{token.LBRACE, "{"},
			{token.LET, "let"},
			{token.IDENT, "a"},
			{token.ASSIGN, "="},
			{token.INT, "1"},
			{token.SEMICOLON, ";"},
			{token.RBRACE, "}"},
			{token.INT, "1"},
			{token.RANGE, ".."},
			{token.INT, "10"},
			{token.SEMICOLON, ";"},
			{token.SPREAD, "..."},
			{token.IDENT, "a"},
			{token.SEMICOLON, ";"},
			{token.EOF, ""},
		}

		l := New(&input)

		for i, tt := range tests {
			tok := l.NextToken()

			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}

			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
		}
	})
}

func TestComments(t *testing.T) {
	t.Run("should ignore single line comments", func(t *testing.T) {
		input := `
		let a = 1; // this is a comment
		// this is a comment
		2 + 3;
		 `

		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
		}{
			{token.LET, "let"},
			{token.IDENT, "a"},
			{token.ASSIGN, "="},
			{token.INT, "1"},
			{token.SEMICOLON, ";"},
			{token.INT, "2"},
			{token.PLUS, "+"},
			{token.INT, "3"},
			{token.SEMICOLON, ";"},
			{token.EOF, ""},
		}
		l := New(&input)
		for i, tt := range tests {
			tok := l.NextToken()
			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong, expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}
			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - Literal wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
		}
	})

	t.Run("should ignore multiline comments", func(t *testing.T) {
		input := `
		let a = 1; /* this is a comment */
		1 + /* this is a comment */ 3;
		/* comment
		with
		multiline */
		2 + 3;
		 `

		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
		}{
			{token.LET, "let"},
			{token.IDENT, "a"},
			{token.ASSIGN, "="},
			{token.INT, "1"},
			{token.SEMICOLON, ";"},
			{token.INT, "1"},
			{token.PLUS, "+"},
			{token.INT, "3"},
			{token.SEMICOLON, ";"},
			{token.INT, "2"},
			{token.PLUS, "+"},
			{token.INT, "3"},
			{token.SEMICOLON, ";"},
			{token.EOF, ""},
		}
		l := New(&input)
		for i, tt := range tests {
			tok := l.NextToken()
			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong, expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}
			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - Literal wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
		}
	})
}

func TestTokenDebugLocators(t *testing.T) {
	t.Run("should count lines", func(t *testing.T) {
		input := `let a = 1;
		// single line comment
		let b = 2;
		/* 
			multiline comment
		 */
		let c = 3;`

		l := New(&input)

		for l.NextToken().Type != token.EOF {
		}

		if l.curLine != 7 {
			t.Fatalf("expected lineCount to be 7, got %d", l.curLine)
		}
	})

	t.Run("tokens should have line count", func(t *testing.T) {
		input := `let a = 1;
		// single line comment
		let b = 2;
		/* 
			multiline comment
		 */
		let c = 3;`

		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
			line            int
		}{
			{token.LET, "let", 1},
			{token.IDENT, "a", 1},
			{token.ASSIGN, "=", 1},
			{token.INT, "1", 1},
			{token.SEMICOLON, ";", 1},
			{token.LET, "let", 3},
			{token.IDENT, "b", 3},
			{token.ASSIGN, "=", 3},
			{token.INT, "2", 3},
			{token.SEMICOLON, ";", 3},
			{token.LET, "let", 7},
			{token.IDENT, "c", 7},
			{token.ASSIGN, "=", 7},
			{token.INT, "3", 7},
			{token.SEMICOLON, ";", 7},
			{token.EOF, "", 7},
		}
		l := New(&input)
		for i, tt := range tests {
			tok := l.NextToken()
			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong, expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}
			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - Literal wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
			if tok.Pos.Line != tt.line {
				t.Fatalf("tests[%d] - line wrong for token '%s', expected=%d, got=%d", i, tok.Literal, tt.line, tok.Pos.Line)
			}
		}
	})

	t.Run("should count columns", func(t *testing.T) {
		input := `let a = 1**2 <= sum( 3 );
		let b = a++;`

		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
			fromCol         int
			toCol           int
		}{
			{token.LET, "let", 1, 4},
			{token.IDENT, "a", 5, 6},
			{token.ASSIGN, "=", 7, 8},
			{token.INT, "1", 9, 10},
			{token.POW, "**", 10, 12},
			{token.INT, "2", 12, 13},
			{token.LTE, "<=", 14, 16},
			{token.IDENT, "sum", 17, 20},
			{token.LPAREN, "(", 20, 21},
			{token.INT, "3", 22, 23},
			{token.RPAREN, ")", 24, 25},
			{token.SEMICOLON, ";", 25, 26},
			{token.LET, "let", 3, 6},
			{token.IDENT, "b", 7, 8},
			{token.ASSIGN, "=", 9, 10},
			{token.IDENT, "a", 11, 12},
			{token.PLUS_PLUS, "++", 12, 14},
			{token.SEMICOLON, ";", 14, 15},
			{token.EOF, "", 15, 15},
		}

		l := New(&input)
		for i, tt := range tests {
			tok := l.NextToken()
			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong, expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}
			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - Literal wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
			if tok.Pos.ColFrom != tt.fromCol {
				t.Fatalf("tests[%d] - columns wrong for token '%s', expected=(colFrom:%d, colTo:%d), got=(colFrom:%d, colTo:%d)", i, tok.Literal, tt.fromCol, tt.toCol, tok.Pos.ColFrom, tok.Pos.ColTo)
			}
		}
	})

	t.Run("should count multiline column token", func(t *testing.T) {
		input := `let a = "hello
		world";`

		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
			fromCol         int
			toCol           int
		}{
			{token.LET, "let", 1, 4},
			{token.IDENT, "a", 5, 6},
			{token.ASSIGN, "=", 7, 8},
			{token.STRING, "hello\n\t\tworld", 9, 9},
		}

		l := New(&input)
		for i, tt := range tests {
			tok := l.NextToken()
			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong, expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}
			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - Literal wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
			if tok.Pos.ColFrom != tt.fromCol {
				t.Fatalf("tests[%d] - colFrom wrong for token '%s', expected=%d, got=%d", i, tok.Literal, tt.fromCol, tok.Pos.ColFrom)
			}
			if tok.Pos.ColTo != tt.toCol {
				t.Fatalf("tests[%d] - colTo wrong for token '%s', expected=%d, got=%d", i, tok.Literal, tt.toCol, tok.Pos.ColTo)
			}
		}
	})

	t.Run("should count multiline line token", func(t *testing.T) {
		input := `let a = "hello
		nice
		world";`

		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
			fromLine        int
			toLine          int
		}{
			{token.LET, "let", 1, 1},
			{token.IDENT, "a", 1, 1},
			{token.ASSIGN, "=", 1, 1},
			{token.STRING, "hello\n\t\tnice\n\t\tworld", 1, 3},
		}

		l := New(&input)
		for i, tt := range tests {
			tok := l.NextToken()
			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong, expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}
			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - Literal wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
			if tok.Pos.Line != tt.fromLine {
				t.Fatalf("tests[%d] - lines wrong for token '%s', expected=(lineFrom:%d, lineTo:%d), got=(lineFrom:%d, lineTo:%d)", i, tok.Literal, tt.fromLine, tt.toLine, tok.Pos.Line, tok.Pos.LineTo)
			}
			if tok.Pos.LineTo != tt.toLine {
				t.Fatalf("tests[%d] - lines wrong for token '%s', expected=(lineFrom:%d, lineTo:%d), got=(lineFrom:%d, lineTo:%d)", i, tok.Literal, tt.fromLine, tt.toLine, tok.Pos.Line, tok.Pos.LineTo)
			}
		}
	})
}

func TestSlashString(t *testing.T) {
	t.Run("should parse slash string", func(t *testing.T) {
		input := `let a = "Hello\n\tWorld\\r";`

		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
		}{
			{token.LET, "let"},
			{token.IDENT, "a"},
			{token.ASSIGN, "="},
			{token.STRING, "Hello\n\tWorld\\r"},
			{token.SEMICOLON, ";"},
			{token.EOF, ""},
		}
		l := New(&input)
		for i, tt := range tests {
			tok := l.NextToken()
			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong, expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}
			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - Literal wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
		}
	})
}

func TestSpecialNumbers(t *testing.T) {
	t.Run("should parse non-decimal numbers", func(t *testing.T) {
		input := `let a = 1;
		let b = 0b1010111;
		let c = 0xF4A06;`

		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
		}{
			{token.LET, "let"},
			{token.IDENT, "a"},
			{token.ASSIGN, "="},
			{token.INT, "1"},
			{token.SEMICOLON, ";"},
			{token.LET, "let"},
			{token.IDENT, "b"},
			{token.ASSIGN, "="},
			{token.INT, "0b1010111"},
			{token.SEMICOLON, ";"},
			{token.LET, "let"},
			{token.IDENT, "c"},
			{token.ASSIGN, "="},
			{token.INT, "0xF4A06"},
			{token.SEMICOLON, ";"},
			{token.EOF, ""},
		}
		l := New(&input)
		for i, tt := range tests {
			tok := l.NextToken()
			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong, expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}
			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - Literal wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
		}
	})
}

func TestUnicodeCharacters(t *testing.T) {
	t.Run("should parse unicode characters", func(t *testing.T) {
		input := `let ᚠᚢᚦᚨᚱᚲ = "Γειά σου Κόσμε";`

		tests := []struct {
			expectedType    token.Type
			expectedLiteral string
		}{
			{token.LET, "let"},
			{token.IDENT, "ᚠᚢᚦᚨᚱᚲ"},
			{token.ASSIGN, "="},
			{token.STRING, "Γειά σου Κόσμε"},
			{token.SEMICOLON, ";"},
		}
		l := New(&input)
		for i, tt := range tests {
			tok := l.NextToken()
			if tok.Type != tt.expectedType {
				t.Fatalf("tests[%d] - tokentype wrong, expected=%q, got=%q", i, tt.expectedType, tok.Type)
			}
			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - Literal wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
		}
	})
}

func TestDigits(t *testing.T) {
	t.Run("should parse digits", func(t *testing.T) {
		tests := []struct {
			input           string
			expectedLiteral string
		}{
			{"1", "1"},
			{"123", "123"},
			{"1234567890", "1234567890"},
			{"123_456_789_0", "1234567890"},
			{"0b10100011", "0b10100011"},
			{"0b101_00011", "0b10100011"},
			{"0xF4A06", "0xF4A06"},
			{"0xF4A_06", "0xF4A06"},
			{"0o1234567", "0o1234567"},
			{"0o123_456_7", "0o1234567"},
		}

		for i, tt := range tests {
			l := New(&tt.input)
			tok := l.NextToken()
			if tok.Literal != tt.expectedLiteral {
				t.Fatalf("tests[%d] - Literal wrong, expected=%q, got=%q", i, tt.expectedLiteral, tok.Literal)
			}
		}
	})
}

func TestRegressionLexerTokens(t *testing.T) {
	type wantToken struct {
		typ     token.Type
		literal string
	}
	tests := []struct {
		name, input string
		want        []wantToken
	}{
		{"empty", "", nil},
		{"whitespace", " \t\r\n", nil},
		{"unicode identifier", "árvíz2", []wantToken{{token.IDENT, "árvíz2"}}},
		{"keyword boundary", "let let2 trueValue", []wantToken{{token.LET, "let"}, {token.IDENT, "let2"}, {token.IDENT, "trueValue"}}},
		{"comment at eof", "// nothing", nil},
		{"block then token", "/* x */42", []wantToken{{token.INT, "42"}}},
		{"adjacent block comments", "/*a*//*b*/42", []wantToken{{token.INT, "42"}}},
		{"mixed comments", "/*a*/ //b\n42", []wantToken{{token.INT, "42"}}},
		{"comments between operators", "1/*a*/+/*b*/2", []wantToken{{token.INT, "1"}, {token.PLUS, "+"}, {token.INT, "2"}}},
		{"range without spaces", "1..2", []wantToken{{token.INT, "1"}, {token.RANGE, ".."}, {token.INT, "2"}}},
		{"comment markers in string", `"/*a*/ //b"`, []wantToken{{token.STRING, "/*a*/ //b"}}},
		{"escaped quote and slash", `"a\"b\\c"`, []wantToken{{token.STRING, "a\"b\\c"}}},
		{"lone dot", ". 1", []wantToken{{token.DOT, "."}, {token.INT, "1"}}},
		{"field access", "x.a", []wantToken{{token.IDENT, "x"}, {token.DOT, "."}, {token.IDENT, "a"}}},
		{"struct keyword", "struct structure", []wantToken{{token.STRUCT, "struct"}, {token.IDENT, "structure"}}},
		{"this keyword", "this thisValue this_name", []wantToken{{token.THIS, "this"}, {token.IDENT, "thisValue"}, {token.IDENT, "this_name"}}},
		{"lone ampersand", "& 1", []wantToken{{token.ILLEGAL, "&"}, {token.INT, "1"}}},
		{"lone pipe", "| 1", []wantToken{{token.ILLEGAL, "|"}, {token.INT, "1"}}},
		{"illegal character advances", "@ 1", []wantToken{{token.ILLEGAL, "@"}, {token.INT, "1"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(&tt.input)
			for i, w := range tt.want {
				got := l.NextToken()
				if got.Type != w.typ || got.Literal != w.literal {
					t.Fatalf("token %d: got (%q,%q), want (%q,%q)", i, got.Type, got.Literal, w.typ, w.literal)
				}
			}
			for i := 0; i < 2; i++ {
				if got := l.NextToken(); got.Type != token.EOF {
					t.Fatalf("expected EOF, got %+v", got)
				}
			}
			if errs := l.PopErrors(); len(errs) != 0 {
				t.Fatalf("unexpected lexer diagnostics: %+v", errs)
			}
		})
	}
}

func TestRegressionLexerDiagnostics(t *testing.T) {
	tests := []struct {
		name, input string
		wantError   bool
	}{
		{"unterminated block comment", "/* never closed", true},
		{"unterminated empty block comment", "/*", true},
		{"unterminated string", `"abc`, true},
		{"dangling escape", "\"abc\\", true},
		{"trailing separator", "123_", true},
		{"repeated separator", "1__2", true},
		{"bad hex prefix", "0xx1", true},
		{"valid separated decimal", "1_234", false},
		{"valid empty comment", "/**/", false},
		{"valid escaped newline", `"a\nb"`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(&tt.input)
			reachedEOF := false
			illegal := false
			for i := 0; i < len([]rune(tt.input))+3; i++ {
				tok := l.NextToken()
				if tok.Type == token.ILLEGAL {
					illegal = true
				}
				if tok.Type == token.EOF {
					reachedEOF = true
					break
				}
			}
			if !reachedEOF {
				t.Fatal("lexer did not reach EOF within token bound")
			}
			errs := l.PopErrors()
			if (len(errs) > 0 || illegal) != tt.wantError {
				t.Errorf("want diagnostic=%v, got errors=%+v illegal=%v", tt.wantError, errs, illegal)
			}
			if again := l.PopErrors(); len(again) != 0 {
				t.Errorf("PopErrors did not drain: %+v", again)
			}
		})
	}
}

func TestRegressionLexerLinePositions(t *testing.T) {
	tests := []struct {
		name, input string
		line, col   int
	}{
		{"LF", "\n42", 2, 1}, {"CRLF", "\r\n42", 2, 1}, {"CR", "\r42", 2, 1},
		{"after line comment", "//a\n42", 2, 1}, {"after block comment", "/*a*/42", 1, 6},
		{"multiline block comment", "/*a\nb*/42", 2, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(&tt.input)
			got := l.NextToken()
			if got.Type != token.INT || got.Literal != "42" {
				t.Fatalf("expected 42, got %+v", got)
			}
			if got.Pos.Line != tt.line || got.Pos.ColFrom != tt.col || got.Pos.LineTo != tt.line || got.Pos.ColTo != tt.col+2 {
				t.Errorf("got span %+v; want line %d columns %d..%d", got.Pos, tt.line, tt.col, tt.col+2)
			}
		})
	}
}

func TestCommentAndNumericBoundaries(t *testing.T) {
	tests := []struct {
		name, input string
		wantError   bool
		literal     string
		line, col   int
	}{
		{"overlapping delimiters", "/*/", true, "", 0, 0},
		{"empty delimiters", "/**/7", false, "7", 1, 5},
		{"adjacent comments", "/**//**/7", false, "7", 1, 9},
		{"comment CRLF", "/*a\r\nb*/7", false, "7", 2, 4},
		{"line comment CR", "//a\r7", false, "7", 2, 1},
		{"invalid base digit", "0b102", true, "", 0, 0},
		{"missing base digits", "0x", true, "", 0, 0},
		{"valid hex separator", "0xA_B", false, "0xAB", 1, 1},
		{"double separator", "0o1__2", true, "", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(&tt.input)
			first := l.NextToken()
			reached := first.Type == token.EOF
			for i := 0; !reached && i < len(tt.input)+2; i++ {
				reached = l.NextToken().Type == token.EOF
			}
			if !reached {
				t.Fatal("lexer did not reach EOF")
			}
			errs := l.PopErrors()
			if (len(errs) != 0) != tt.wantError {
				t.Fatalf("errors=%+v, want error=%v", errs, tt.wantError)
			}
			if !tt.wantError && (first.Type != token.INT || first.Literal != tt.literal || first.Pos.Line != tt.line || first.Pos.ColFrom != tt.col) {
				t.Errorf("unexpected token %+v", first)
			}
		})
	}
}

func TestDoubleTokens(t *testing.T) {
	tests := []struct {
		input    string
		kinds    []token.Type
		literals []string
	}{
		{"34.5385", []token.Type{token.DOUBLE}, []string{"34.5385"}},
		{"0.0", []token.Type{token.DOUBLE}, []string{"0.0"}},
		{"-1.25", []token.Type{token.MINUS, token.DOUBLE}, []string{"-", "1.25"}},
		{"1_000.2_5", []token.Type{token.DOUBLE}, []string{"1000.25"}},
		{"double", []token.Type{token.T_DOUBLE}, []string{"double"}},
		{"doubleValue", []token.Type{token.IDENT}, []string{"doubleValue"}},
		{"1..5", []token.Type{token.INT, token.RANGE, token.INT}, []string{"1", "..", "5"}},
		{"1.25..5", []token.Type{token.DOUBLE, token.RANGE, token.INT}, []string{"1.25", "..", "5"}},
		{"...1.25", []token.Type{token.SPREAD, token.DOUBLE}, []string{"...", "1.25"}},
		{"0x12", []token.Type{token.INT}, []string{"0x12"}},
		{"1.25+2.5", []token.Type{token.DOUBLE, token.PLUS, token.DOUBLE}, []string{"1.25", "+", "2.5"}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(&tt.input)
			for i, kind := range tt.kinds {
				tok := l.NextToken()
				if tok.Type != kind || tok.Literal != tt.literals[i] {
					t.Fatalf("token %d: want %s %q, got %+v", i, kind, tt.literals[i], tok)
				}
			}
			if tok := l.NextToken(); tok.Type != token.EOF {
				t.Fatalf("expected EOF, got %+v", tok)
			}
			if errs := l.PopErrors(); len(errs) != 0 {
				t.Fatalf("unexpected lexer errors: %+v", errs)
			}
		})
	}
}

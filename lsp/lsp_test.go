package lsp

import (
	"strings"
	"testing"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func TestHover(t *testing.T) {
	tests := []struct {
		name, input, signature, doc string
		line, col                   uint32
	}{
		{"integer", "let x = 1;\nx;", "let x : i64", "", 1, 0},
		{"struct", "type S struct<a:double,mut b:bool,c:i64?=10>;\nlet x:S={1.25,true};\nx;", "let x : struct<a:double,mut b:bool,c:i64?>", "", 2, 0},
		{"double", "let x = 1 + 2.5;\nx;", "let x : double", "", 1, 0},
		{"string", `let x = "a"; x;`, "let x : string", "", 0, 4},
		{"mutable", "let mut x = true;\nx;", "let mut x : bool", "", 1, 0},
		{"function", "let f = (a: i64): double => { a + 0.5; };\nf(1);", "let f : func<(i64)->double>", "", 1, 0},
		{"single comment", "// A number\nlet x = 1;\nx;", "let x : i64", "A number", 2, 0},
		{"three comments", "// First\n// Second\n// Third\nlet x = 1;\nx;", "let x : i64", "First\nSecond\nThird", 4, 0},
		{"block comment", "/* First\n * Second\n */\nlet x = 1;\nx;", "let x : i64", "First\nSecond", 4, 0},
		{"inline block", "/* First */\nlet x = 1;\nx;", "let x : i64", "First", 2, 0},
		{"blank line", "// Detached\n\nlet x = 1;\nx;", "let x : i64", "", 3, 0},
		{"trailing comment", "let y = 2; // Not documentation\nlet x = 1;\nx;", "let x : i64", "", 2, 0},
		{"other symbol", "// Other\nlet y = 2;\nlet x = 1;\nx;", "let x : i64", "", 3, 0},
		{"comment markers in string", "let y = \"/* fake */\";\nlet x = 1;\nx;", "let x : i64", "", 2, 0},
		{"crlf", "// First\r\n// Second\r\nlet x = 1;\r\nx;", "let x : i64", "First\nSecond", 3, 0},
		{"local", "let f = () => {\n // local docs\n let x = 1;\n x;\n};", "let x : i64", "local docs", 3, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := hoverForSource(tt.input, protocol.Position{Line: tt.line, Character: tt.col})
			if err != nil || got == nil {
				t.Fatalf("hover: %+v, %v", got, err)
			}
			markup, ok := got.Contents.(*protocol.MarkupContent)
			if !ok || !strings.Contains(markup.Value, "```shark\n"+tt.signature+"\n```") {
				t.Fatalf("signature: %+v", got.Contents)
			}
			_, doc, _ := strings.Cut(markup.Value, "\n```\n\n")
			if doc != tt.doc {
				t.Fatalf("doc: got %q want %q", doc, tt.doc)
			}
		})
	}
}

func TestDefinition(t *testing.T) {
	tests := []struct {
		input             string
		line, col         uint32
		wantLine, wantCol uint32
	}{
		{"let x = 1;\nx;", 1, 0, 0, 4},
		{"// doc\nlet mut x = 2;\nx;", 2, 0, 1, 8},
		{"let f = () => {\n let x = 1;\n x;\n};", 2, 1, 1, 5},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			sym, ok := symbolAtSource(tt.input, protocol.Position{Line: tt.line, Character: tt.col})
			if !ok || sym.Pos == nil {
				t.Fatal("definition not found")
			}
			got := sourceRange(tt.input, *sym.Pos).Start
			if got.Line != tt.wantLine || got.Character != tt.wantCol {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestDiagnostics(t *testing.T) {
	tests := []struct {
		name, input, message string
		line, col            uint32
	}{
		{"valid", "let x = 1 + 2.5;", "", 0, 0},
		{"type error", "let x = 1 + \"a\";", "Operator '+'", 0, 10},
		{"parser error", "let = 1;", "", 0, 0},
		{"unknown symbol", "missing;", "", 0, 0},
		{"unicode column", "\"😀\" + 1;", "Operator '+'", 0, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sourceDiagnostics(tt.input)
			if tt.name == "valid" {
				if len(got) != 0 {
					t.Fatalf("unexpected: %+v", got)
				}
				return
			}
			if len(got) == 0 {
				t.Fatal("missing diagnostic")
			}
			if tt.message != "" && (!strings.Contains(got[0].Message, tt.message) || got[0].Range.Start.Line != tt.line || got[0].Range.Start.Character != tt.col) {
				t.Fatalf("unexpected diagnostic %+v", got[0])
			}
		})
	}
}

func TestDocumentDiagnostics(t *testing.T) {
	var published []protocol.PublishDiagnosticsParams
	ctx := &glsp.Context{Notify: func(method string, params any) {
		if method != "textDocument/publishDiagnostics" {
			t.Fatalf("unexpected method %s", method)
		}
		published = append(published, params.(protocol.PublishDiagnosticsParams))
	}}
	uri := protocol.DocumentUri("file:///shark-unsaved-test.shark")
	open := &protocol.DidOpenTextDocumentParams{TextDocument: protocol.TextDocumentItem{URI: uri, Version: 1, Text: `1 + "x";`}}
	if err := didOpen(ctx, open); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { documentMu.Lock(); delete(documents, uri); documentMu.Unlock() })
	change := &protocol.DidChangeTextDocumentParams{TextDocument: protocol.VersionedTextDocumentIdentifier{TextDocumentIdentifier: protocol.TextDocumentIdentifier{URI: uri}, Version: 2}, ContentChanges: []any{protocol.TextDocumentContentChangeEventWhole{Text: "let x = 2;"}}}
	if err := didChange(ctx, change); err != nil {
		t.Fatal(err)
	}
	if text, err := documentSource(uri); err != nil || text != "let x = 2;" {
		t.Fatalf("snapshot: %q, %v", text, err)
	}
	if err := didClose(ctx, &protocol.DidCloseTextDocumentParams{TextDocument: protocol.TextDocumentIdentifier{URI: uri}}); err != nil {
		t.Fatal(err)
	}
	if len(published) != 3 || len(published[0].Diagnostics) == 0 || len(published[1].Diagnostics) != 0 || len(published[2].Diagnostics) != 0 {
		t.Fatalf("unexpected notifications: %+v", published)
	}
}

func TestStructDiagnostics(t *testing.T) {
	cases := []struct {
		name, input string
		valid       bool
	}{
		{"valid", `type S struct<mut a:i64>; let x:S={1}; x.a=2;`, true},
		{"wrong field type", `type S struct<a:i64>; let x:S={true};`, false},
		{"unknown field", `type S struct<a:i64>; let x:S={1}; x.b;`, false},
		{"immutable field", `type S struct<a:i64>; let x:S={1}; x.a=2;`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sourceDiagnostics(tc.input); (len(got) == 0) != tc.valid {
				t.Fatalf("valid=%v diagnostics=%+v", tc.valid, got)
			}
		})
	}
}

func TestThisDiagnostics(t *testing.T) {
	cases := []struct {
		name, input string
		valid       bool
	}{
		{"valid", `type S struct<mut a:i64,f?=()=>{this.a=2;}>; let x:S={1}; x.f();`, true},
		{"outside", `this.a;`, false},
		{"unknown member", `type S struct<a:i64,f?=()=>{this.b;}>;`, false},
		{"immutable", `type S struct<a:i64,f?=()=>{this.a=2;}>;`, false},
		{"wrong type", `type S struct<mut a:i64,f?=()=>{this.a=true;}>;`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sourceDiagnostics(tc.input); (len(got) == 0) != tc.valid {
				t.Fatalf("valid=%v diagnostics=%+v", tc.valid, got)
			}
		})
	}
}

func TestStructMemberHover(t *testing.T) {
	tests := []struct {
		name, input, signature, doc string
	}{
		{"reported_field", "type Person struct<\n // Years of age\n mut age:i64\n>;\nlet p:Person={26};\np.@age;", "mut age : i64", "Years of age"},
		{"reported_method", "type Person struct<name:string,\n // Greeting method\n greet = ():string => { this.name; }\n>;\nlet p:Person={\"Peter\"};\np.@greet();", "greet : func<()->string>", "Greeting method"},
		{"inferred_field", `type S struct<value>; let x:S={42}; x.@value;`, "value : i64", ""},
		{"implicit_default", `type S struct<value = 1.25>; let x:S={}; x.@value;`, "value : double", ""},
		{"explicit_default", `type S struct<value:i64?=42>; let x:S={}; x.@value;`, "value : i64", ""},
		{"optional_method_parameter", `type S struct<f = (n:i64=2):i64 => { n+1; }>; let x:S={}; x.@f();`, "f : func<(i64?)->i64>", ""},
		{"function_valued_field", `type S struct<f:func<(i64)->i64>>; let x:S={ (n:i64):i64 => { n; } }; x.@f(1);`, "f : func<(i64)->i64>", ""},
		{"member_not_global", `let value=true; type S struct<value:i64>; let x:S={1}; x.@value;`, "value : i64", ""},
		{"two_receivers_same_line", `type A struct<v:i64>; type B struct<v:string>; let a:A={1}; let b:B={"b"}; a.v; b.@v;`, "v : string", ""},
		{"same_name_first_receiver", `type A struct<v:i64>; type B struct<v:string>; let a:A={1}; let b:B={"b"}; a.@v; b.v;`, "v : i64", ""},
		{"nested_receiver", "type A struct<\n // Inner value\n v:i64\n>; type B struct<a:A>; let b:B={a:{v:1}}; b.a.@v;", "v : i64", "Inner value"},
		{"indexed_receiver", `type S struct<v:i64>; let x:S={1}; let xs=[x]; xs[0].@v;`, "v : i64", ""},
		{"call_receiver", `type S struct<v:i64>; let make=():S=>{S({1});}; make().@v;`, "v : i64", ""},
		{"local_receiver", "type S struct<v:i64>;\nlet f=()=>{\n let x:S={1};\n x.@v;\n};", "v : i64", ""},
		{"this_receiver", "type S struct<\n // Counter\n mut v:i64,\n f = ():i64 => {\n this.@v;\n },\n later=2\n>;", "mut v : i64", "Counter"},
		{"assignment", `type S struct<mut v:i64>; let x:S={1}; x.@v=2;`, "mut v : i64", ""},
		{"invalid_assignment_still_has_type", `type S struct<v:i64>; let x:S={1}; x.@v=2;`, "v : i64", ""},
		{"field_declaration", "type S struct<\n // Count\n mut @v:i64\n>;", "mut v : i64", "Count"},
		{"method_declaration", "type S struct<\n /* Adds one */\n @f = (n:i64=2):i64 => {\n n+1;\n }\n>;", "f : func<(i64?)->i64>", "Adds one"},
		{"block_documentation", "type S struct<\n /* First\n * Second\n */\n v:i64\n>; let x:S={1}; x.@v;", "v : i64", "First\nSecond"},
		{"detached_documentation", "type S struct<\n // Detached\n\n v:i64\n>; let x:S={1}; x.@v;", "v : i64", ""},
		{"trailing_documentation", "type S struct<a:i64, // belongs to a\n v:i64\n>; let x:S={1,2}; x.@v;", "v : i64", ""},
		{"crlf_documentation", "type S struct<\r\n // Count\r\n mut v:i64\r\n>;\r\nlet x:S={1};\r\nx.@v;", "mut v : i64", "Count"},
		{"utf16_position", `type S struct<v:i64>; let x:S={1}; "😀"; x.@v;`, "v : i64", ""},
		{"unknown_member", `type S struct<v:i64>; let x:S={1}; x.@missing;`, "", ""},
		{"unknown_member_not_global", `let missing=1; type S struct<v:i64>; let x:S={1}; x.@missing;`, "", ""},
		{"nonstruct_not_global", `let v=1; let x=2; x.@v;`, "", ""},
		{"unknown_receiver_not_global", `let v=1; missing.@v;`, "", ""},
		{"dynamic_receiver_not_global", `let v=1; let f=(x:any)=>{x.@v;};`, "", ""},
		{"unknown_this_member", `let v=1; type S struct<a:i64,f=()=>{this.@v;}>;`, "", ""},
		{"dot_not_member", `type S struct<v:i64>; let x:S={1}; x@.v;`, "", ""},
		{"comment_not_member", "type S struct<v:i64>; let x:S={1}; // x.@v\nx.v;", "", ""},
		{"string_not_member", `type S struct<v:i64>; let x:S={1}; "x.@v";`, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before, after, ok := strings.Cut(tt.input, "@")
			if !ok || strings.Contains(after, "@") {
				t.Fatal("expected exactly one cursor marker")
			}
			lines := sourceLines(before)
			var col uint32
			for _, r := range lines[len(lines)-1] {
				col++
				if r > 0xffff {
					col++
				}
			}
			content := before + after
			if tt.name == "reported_field" || tt.name == "reported_method" {
				if diagnostics := sourceDiagnostics(content); len(diagnostics) != 0 {
					t.Fatalf("reproduction must be valid Shark: %+v", diagnostics)
				}
			}
			got, err := hoverForSource(content, protocol.Position{Line: uint32(len(lines) - 1), Character: col})
			if err != nil {
				t.Fatal(err)
			}
			if tt.signature == "" {
				if got != nil {
					t.Fatalf("unexpected hover: %+v", got.Contents)
				}
				return
			}
			if got == nil {
				t.Fatal("missing member hover")
			}
			markup, ok := got.Contents.(*protocol.MarkupContent)
			if !ok || markup.Kind != protocol.MarkupKindMarkdown {
				t.Fatalf("unexpected hover markup: %+v", got.Contents)
			}
			want := "**Shark Struct Member**\n```shark\n" + tt.signature + "\n```"
			if tt.doc != "" {
				want += "\n\n" + tt.doc
			}
			if markup.Value != want {
				t.Fatalf("hover: got %q want %q", markup.Value, want)
			}
		})
	}
}

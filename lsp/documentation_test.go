package lsp

import "testing"

func TestDocumentationAbove(t *testing.T) {
	tests := []struct {
		name, input, want string
		line              int
	}{
		{"one line", "// A\nlet x = 1;", "A", 2},
		{"three lines", "// A\n// B\n// C\nlet x = 1;", "A\nB\nC", 4},
		{"block", "/* A\n * B\n */\nlet x = 1;", "A\nB", 4},
		{"block one line", "/* A */\nlet x = 1;", "A", 2},
		{"indented", "  // A\n  // B\n  let x = 1;", "A\nB", 3},
		{"blank line", "// A\n\nlet x = 1;", "", 3},
		{"stop at blank line", "// Old\n\n// New\nlet x = 1;", "New", 4},
		{"trailing comment", "let y = 1; // A\nlet x = 2;", "", 2},
		{"trailing block", "let y = 1; /* A */\nlet x = 2;", "", 2},
		{"quoted markers", "let y = \"/* A */\";\nlet x = 2;", "", 2},
		{"quoted escaped quote", "let y = \"\\\"// A\";\n// Real\nlet x = 2;", "Real", 3},
		{"block internal slashes", "/* A // B\n C */\nlet x = 2;", "A // B\nC", 3},
		{"empty comment line", "// A\n//\n// C\nlet x = 2;", "A\n\nC", 4},
		{"mixed adjacent kinds", "/* Old */\n// New\nlet x = 2;", "New", 3},
		{"first line", "let x = 1;", "", 1},
		{"out of bounds", "let x = 1;", "", 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := documentationAbove(tt.input, tt.line); got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}

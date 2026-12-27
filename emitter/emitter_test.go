package emitter

import (
	"bytes"
	"shark/config"
	"strings"
	"testing"
)

func TestStaticTypeDiagnostics(t *testing.T) {
	tests := []struct {
		name, input, message string
	}{
		{"valid mixed arithmetic", "let x = 1 + 2.5;", ""},
		{"invalid arithmetic", `let x = 1 + "a";`, "Operator '+'"},
		{"invalid comparison", `1 < "a";`, "Operator '<'"},
		{"invalid argument", `let f = (a: i64) => { a; }; f("a");`, "argument 1"},
		{"invalid return", `let f = (): i64 => { "a"; };`, "expected return type"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			filename := "typecheck.shark"
			conf := config.NewDefaultVmConf()
			e := New(&filename, &output, &conf)
			bc := e.Compile(&tt.input)
			if tt.message == "" {
				if bc == nil || output.Len() != 0 {
					t.Fatalf("unexpected diagnostics: %s", output.String())
				}
				return
			}
			if bc != nil || !strings.Contains(output.String(), tt.message) || !strings.Contains(output.String(), filename) {
				t.Fatalf("expected source diagnostic containing %q, got %q", tt.message, output.String())
			}
		})
	}
}

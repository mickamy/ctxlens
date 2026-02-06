package diagnostic_test

import (
	"go/token"
	"testing"

	"github.com/mickamy/ctxlens/diagnostic"
)

func TestSeverity_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		severity diagnostic.Severity
		want     string
	}{
		{"info", diagnostic.SeverityInfo, "info"},
		{"warning", diagnostic.SeverityWarning, "warning"},
		{"error", diagnostic.SeverityError, "error"},
		{"unknown", diagnostic.Severity(-1), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.severity.String(); got != tt.want {
				t.Errorf("Severity.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDiagnostic(t *testing.T) {
	t.Parallel()

	rule := diagnostic.Rule{
		ID:          "CL001",
		Severity:    diagnostic.SeverityError,
		Description: "CancelFunc is never called",
	}

	pos := token.Position{
		Filename: "server.go",
		Line:     34,
		Column:   12,
	}

	d := diagnostic.Diagnostic{
		Rule:    rule,
		Pos:     pos,
		Message: "cancel is never called",
		Detail:  "risk: child goroutines may leak",
	}

	if d.Rule.ID != "CL001" {
		t.Errorf("Rule.ID = %q, want %q", d.Rule.ID, "CL001")
	}
	if d.Pos.Filename != "server.go" {
		t.Errorf("Pos.Filename = %q, want %q", d.Pos.Filename, "server.go")
	}
	if d.Pos.Line != 34 {
		t.Errorf("Pos.Line = %d, want %d", d.Pos.Line, 34)
	}
	if d.Message != "cancel is never called" {
		t.Errorf("Message = %q, want %q", d.Message, "cancel is never called")
	}
}

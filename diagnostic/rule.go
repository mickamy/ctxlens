package diagnostic

import "go/token"

// Severity represents the severity level of a diagnostic rule.
// Values are ordered by increasing severity (Info < Warning < Error).
type Severity int

const (
	SeverityInfo    Severity = iota // informational finding
	SeverityWarning                 // potential issue
	SeverityError                   // definite issue
)

func (s Severity) String() string {
	switch s {
	case SeverityInfo:
		return "info"
	case SeverityWarning:
		return "warning"
	case SeverityError:
		return "error"
	default:
		return "unknown"
	}
}

// Rule defines a diagnostic rule with a unique ID.
type Rule struct {
	ID          string
	Severity    Severity
	Description string
}

// Diagnostic represents a single diagnostic finding at a specific source location.
type Diagnostic struct {
	Rule    Rule
	Pos     token.Position
	Message string
	Detail  string
}

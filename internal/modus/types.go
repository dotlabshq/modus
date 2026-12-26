// Package modus implements Modus 0.1: typed, trackable statements in Markdown.
//
// The normative description is SPEC.md at the repository root. This package
// is the reference implementation and uses only the Go standard library.
package modus

import "sort"

// Version is the only document version this implementation accepts.
const Version = "0.1"

// Types lists the seven statement types, in the order used by the writing guide.
var Types = []string{"fact", "guess", "unknown", "want", "must", "never", "decided"}

// Fields lists the nine metadata fields.
var Fields = []string{"because", "source", "by", "watch", "pin", "check", "as_of", "recheck", "until"}

// Tracking states. A statement can carry more than one (for example
// "changed" and "overdue").
const (
	StateUnchanged     = "unchanged"     // watched files hash to the recorded pin
	StateChanged       = "changed"       // watched files no longer hash to the pin
	StateIndeterminate = "indeterminate" // watch is set but cannot be evaluated
	StateScheduled     = "scheduled"     // recheck date is in the future
	StateOverdue       = "overdue"       // recheck date has been reached
	StateUntracked     = "untracked"     // neither watch nor recheck
)

// States lists every tracking state in display order.
var States = []string{StateChanged, StateOverdue, StateIndeterminate, StateUnchanged, StateScheduled, StateUntracked}

// Severity of a diagnostic.
const (
	SevError   = "error"
	SevWarning = "warning"
)

// Diagnostic is one finding about a document.
type Diagnostic struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// Statement is the single unit of Modus: one annotated list item.
type Statement struct {
	File     string            `json:"file"`
	Line     int               `json:"line"`
	Type     string            `json:"type"`
	Text     string            `json:"text"`
	Fields   map[string]string `json:"fields"`
	Tracking *Tracking         `json:"tracking,omitempty"`

	textParts []string
	pos       map[string]fieldPos
	invalid   map[string]bool
}

// HasErrors reports whether any field of the statement failed validation.
func (s *Statement) HasErrors() bool { return len(s.invalid) > 0 }

// fieldPos records which source lines hold a field (1-based, inclusive).
type fieldPos struct{ start, end int }

// Tracking is the computed review status of a statement. It reports the need
// for review. It never reports that a statement is true.
type Tracking struct {
	States  []string `json:"states"`
	Pin     string   `json:"pin,omitempty"`     // digest recorded in the document
	Digest  string   `json:"digest,omitempty"`  // digest of the watched files now
	Matched int      `json:"matched,omitempty"` // number of watched files
	Due     string   `json:"due,omitempty"`     // as_of + recheck, ISO date
	Reason  string   `json:"reason,omitempty"`  // why the state is indeterminate
}

// Has reports whether the tracking result carries the given state.
func (t *Tracking) Has(state string) bool {
	if t == nil {
		return false
	}
	for _, s := range t.States {
		if s == state {
			return true
		}
	}
	return false
}

// NeedsReview reports whether a person should look at the statement again.
func (t *Tracking) NeedsReview() bool {
	return t.Has(StateChanged) || t.Has(StateOverdue) || t.Has(StateIndeterminate)
}

// Document is one parsed Markdown file.
type Document struct {
	File        string
	OptedIn     bool
	Version     string
	Statements  []*Statement
	Diagnostics []Diagnostic

	rawLines []string // source split after "\n", line endings kept
}

func (d *Document) diag(line int, code, sev, msg string) {
	d.Diagnostics = append(d.Diagnostics, Diagnostic{File: d.File, Line: line, Code: code, Severity: sev, Message: msg})
}

func (d *Document) sortDiagnostics() {
	sort.SliceStable(d.Diagnostics, func(i, j int) bool {
		a, b := d.Diagnostics[i], d.Diagnostics[j]
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Code < b.Code
	})
}

func isType(s string) bool  { return contains(Types, s) }
func isField(s string) bool { return contains(Fields, s) }

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

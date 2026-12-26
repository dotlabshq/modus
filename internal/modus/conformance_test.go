package modus

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"
)

// The conformance suite lives in testdata/ at the repository root. It is
// plain data so that an implementation in another language can run it too.
const testdataDir = "../../testdata"

type wantStatement struct {
	Line   int               `json:"line"`
	Type   string            `json:"type"`
	Text   string            `json:"text"`
	Fields map[string]string `json:"fields"`
}

type wantDiag struct {
	Line int    `json:"line"`
	Code string `json:"code"`
}

type parseCase struct {
	OptedIn     bool            `json:"opted_in"`
	Statements  []wantStatement `json:"statements"`
	Diagnostics []wantDiag      `json:"diagnostics"`
}

func TestConformanceParsing(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(testdataDir, "conformance", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no conformance cases found: %v", err)
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join(dir, "input.md"))
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(dir, "expected.json"))
			if err != nil {
				t.Fatal(err)
			}
			var want parseCase
			if err := json.Unmarshal(raw, &want); err != nil {
				t.Fatal(err)
			}

			doc := Parse("input.md", src)
			if doc.OptedIn != want.OptedIn {
				t.Errorf("opted_in = %v, want %v", doc.OptedIn, want.OptedIn)
			}
			got := []wantStatement{}
			for _, st := range doc.Statements {
				got = append(got, wantStatement{st.Line, st.Type, st.Text, st.Fields})
			}
			if !reflect.DeepEqual(got, want.Statements) {
				t.Errorf("statements\n got: %s\nwant: %s", toJSON(got), toJSON(want.Statements))
			}
			gotDiags := []wantDiag{}
			for _, d := range doc.Diagnostics {
				gotDiags = append(gotDiags, wantDiag{d.Line, d.Code})
			}
			if !reflect.DeepEqual(gotDiags, want.Diagnostics) {
				t.Errorf("diagnostics\n got: %s\nwant: %s", toJSON(gotDiags), toJSON(want.Diagnostics))
			}
		})
	}
}

type trackingCase struct {
	Today      string            `json:"today"`
	Digests    map[string]string `json:"digests"`
	Statements []struct {
		Line    int      `json:"line"`
		States  []string `json:"states"`
		Matched int      `json:"matched"`
		Digest  string   `json:"digest"`
		Due     string   `json:"due"`
	} `json:"statements"`
	Diagnostics []wantDiag `json:"diagnostics"`
}

func loadTrackingCase(t *testing.T) trackingCase {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(testdataDir, "tracking", "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var want trackingCase
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	return want
}

func mustDate(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse(dateLayout, s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// evaluateRepo parses AGENTS.md in root and evaluates every statement.
func evaluateRepo(t *testing.T, root, today string) (*Context, *Document, []wantDiag) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := Parse("AGENTS.md", src)
	ctx := NewContext(root, mustDate(t, today))
	var diags []wantDiag
	for _, st := range doc.Statements {
		ds, err := ctx.Evaluate(st)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range ds {
			diags = append(diags, wantDiag{d.Line, d.Code})
		}
	}
	sort.SliceStable(diags, func(i, j int) bool { return diags[i].Line < diags[j].Line })
	return ctx, doc, diags
}

func checkTracking(t *testing.T, doc *Document, diags []wantDiag, want trackingCase) {
	t.Helper()
	if len(doc.Statements) != len(want.Statements) {
		t.Fatalf("got %d statements, want %d", len(doc.Statements), len(want.Statements))
	}
	for i, w := range want.Statements {
		st := doc.Statements[i]
		tr := st.Tracking
		if st.Line != w.Line {
			t.Errorf("statement %d: line %d, want %d", i, st.Line, w.Line)
		}
		if !reflect.DeepEqual(tr.States, w.States) {
			t.Errorf("line %d: states %v, want %v", w.Line, tr.States, w.States)
		}
		if tr.Matched != w.Matched {
			t.Errorf("line %d: matched %d, want %d", w.Line, tr.Matched, w.Matched)
		}
		if tr.Digest != w.Digest {
			t.Errorf("line %d: digest %q, want %q", w.Line, tr.Digest, w.Digest)
		}
		if tr.Due != w.Due {
			t.Errorf("line %d: due %q, want %q", w.Line, tr.Due, w.Due)
		}
	}
	if !reflect.DeepEqual(diags, want.Diagnostics) {
		t.Errorf("diagnostics\n got: %s\nwant: %s", toJSON(diags), toJSON(want.Diagnostics))
	}
}

func TestConformanceTracking(t *testing.T) {
	want := loadTrackingCase(t)
	root := copyTree(t, filepath.Join(testdataDir, "tracking", "repo"))
	ctx, doc, diags := evaluateRepo(t, root, want.Today)
	if ctx.Mode != "walk" {
		t.Errorf("file listing mode = %q, want walk", ctx.Mode)
	}
	checkTracking(t, doc, diags, want)
}

// The digests in expected.json were computed with sha256sum, not with this
// program. This test checks the algorithm of SPEC.md section 7.3 against them.
func TestDigestMatchesIndependentComputation(t *testing.T) {
	want := loadTrackingCase(t)
	root := copyTree(t, filepath.Join(testdataDir, "tracking", "repo"))
	ctx := NewContext(root, mustDate(t, want.Today))
	for files, digest := range want.Digests {
		got, err := ctx.Digest(splitSpaces(files))
		if err != nil {
			t.Fatal(err)
		}
		if got != digest {
			t.Errorf("digest of %q = %s, want %s", files, got, digest)
		}
	}
}

func toJSON(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

func splitSpaces(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ' ' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// copyTree copies a directory into a fresh temporary directory, so that tests
// never run inside the repository's own git work tree.
func copyTree(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

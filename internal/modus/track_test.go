package modus

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGlob(t *testing.T) {
	cases := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"src/a.txt", "src/a.txt", true},
		{"src/a.txt", "src/a.txt.bak", false},
		{"src/*.txt", "src/a.txt", true},
		{"src/*.txt", "src/sub/c.txt", false},
		{"src/**", "src/a.txt", true},
		{"src/**", "src/sub/c.txt", true},
		{"src/**", "src", false},
		{"src/**", "srcs/a.txt", false},
		{"**/*.txt", "a.txt", true},
		{"**/*.txt", "src/sub/c.txt", true},
		{"**/*.txt", "src/a.go", false},
		{"src/**/c.txt", "src/c.txt", true},
		{"src/**/c.txt", "src/sub/deep/c.txt", true},
		{"src/sub/?.txt", "src/sub/c.txt", true},
		{"src/sub/?.txt", "src/sub/cc.txt", false},
		{"go.mod", "go.mod", true},
		{"go.mod", "sub/go.mod", false},
		{"a.b", "axb", false},
		{"dir/[x].txt", "dir/[x].txt", true},
		{"dir/[x].txt", "dir/x.txt", false},
		{"données/*.csv", "données/été.csv", true},
	}
	for _, c := range cases {
		p, err := NormalizePattern(c.pattern)
		if err != nil {
			t.Errorf("NormalizePattern(%q): %v", c.pattern, err)
			continue
		}
		re, err := CompileGlob(p)
		if err != nil {
			t.Errorf("CompileGlob(%q): %v", p, err)
			continue
		}
		if got := re.MatchString(c.path); got != c.want {
			t.Errorf("%q matches %q = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestNormalizePattern(t *testing.T) {
	ok := map[string]string{
		"src/a.txt":   "src/a.txt",
		" `src/**` ":  "src/**",
		"./go.mod":    "go.mod",
		"docs/":       "docs/**",
		"`docs/`":     "docs/**",
		"a/b/../c":    "", // rejected below
		"/etc/passwd": "",
		`a\b`:         "",
		"":            "",
		"`":           "",
	}
	for in, want := range ok {
		got, err := NormalizePattern(in)
		if want == "" {
			if err == nil {
				t.Errorf("NormalizePattern(%q) = %q, want an error", in, got)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("NormalizePattern(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(string(data), "\n")
}

func TestConfirm(t *testing.T) {
	want := loadTrackingCase(t)
	root := copyTree(t, filepath.Join(testdataDir, "tracking", "repo"))
	ctx, doc, _ := evaluateRepo(t, root, want.Today)
	before := readLines(t, filepath.Join(root, "AGENTS.md"))

	// Line 11: stale pin is replaced. Line 15: missing pin is inserted after
	// watch. Line 26: calendar statement gets today's date.
	out, done, err := ctx.Confirm(doc, []int{11, 15, 26}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(done) != 3 {
		t.Fatalf("got %d confirmations, want 3", len(done))
	}
	after := strings.Split(string(out), "\n")
	if len(after) != len(before)+1 {
		t.Fatalf("got %d lines, want %d (one inserted pin line)", len(after), len(before)+1)
	}
	pinB := "  - pin: " + want.Digests["src/b.txt"][:PinLength]
	pinD := "  - pin: " + want.Digests["docs/readme.txt"][:PinLength]
	if after[13] != pinB {
		t.Errorf("line 14 = %q, want %q", after[13], pinB)
	}
	if after[16] != "  - watch: docs/" || after[17] != pinD {
		t.Errorf("lines 17-18 = %q, %q; want the watch line then %q", after[16], after[17], pinD)
	}
	if after[28] != "  - as_of: "+want.Today {
		t.Errorf("line 29 = %q, want as_of %s", after[28], want.Today)
	}
	// Every other line is untouched.
	changed := map[int]bool{13: true, 27: true} // indexes into before
	for i, j := 0, 0; i < len(before); i, j = i+1, j+1 {
		if j == 17 {
			j++ // skip the inserted line
		}
		if !changed[i] && before[i] != after[j] {
			t.Errorf("line %d changed unexpectedly: %q -> %q", i+1, before[i], after[j])
		}
	}

	// After writing, the confirmed statements are no longer flagged.
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), out, 0o644); err != nil {
		t.Fatal(err)
	}
	_, doc2, _ := evaluateRepo(t, root, want.Today)
	for _, st := range doc2.Statements {
		switch st.Text {
		case "Pin is stale.", "No pin yet.":
			if !st.Tracking.Has(StateUnchanged) {
				t.Errorf("%q: states %v, want unchanged", st.Text, st.Tracking.States)
			}
		case "Calendar only, overdue.":
			if !st.Tracking.Has(StateScheduled) {
				t.Errorf("%q: states %v, want scheduled", st.Text, st.Tracking.States)
			}
		}
	}

	// Confirming again changes nothing.
	ctx3, doc3, _ := evaluateRepo(t, root, want.Today)
	out3, done3, err := ctx3.Confirm(doc3, []int{11, 15}, false)
	if err != nil {
		t.Fatal(err)
	}
	if string(out3) != string(out) {
		t.Error("second confirm rewrote the document")
	}
	for _, c := range done3 {
		if c.Changed {
			t.Errorf("line %d reported as changed on second confirm", c.Line)
		}
	}
}

func TestConfirmErrors(t *testing.T) {
	want := loadTrackingCase(t)
	root := copyTree(t, filepath.Join(testdataDir, "tracking", "repo"))
	ctx, doc, _ := evaluateRepo(t, root, want.Today)
	for name, line := range map[string]int{
		"not a statement line":  4,
		"untracked statement":   40,
		"watch matches nothing": 18,
	} {
		if _, _, err := ctx.Confirm(doc, []int{line}, false); err == nil {
			t.Errorf("%s (line %d): no error", name, line)
		}
	}
	// --missing mode never touches as_of, so a calendar-only statement fails.
	if _, _, err := ctx.Confirm(doc, []int{26}, true); err == nil {
		t.Error("pin-only confirm of a calendar-only statement: no error")
	}
}

func TestConfirmKeepsCRLF(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "<!-- modus 0.1 -->\r\n\r\n- @fact CRLF.\r\n  - source: a.txt\r\n  - watch: a.txt"
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, doc, _ := evaluateRepo(t, root, "2026-11-24")
	out, _, err := ctx.Confirm(doc, []int{3}, false)
	if err != nil {
		t.Fatal(err)
	}
	// The digest prefix is from an independent SHA-256 manifest of a.txt.
	want := src + "\r\n  - pin: 1676176df7ca"
	if string(out) != want {
		t.Errorf("got %q\nwant %q", out, want)
	}
}

// A statement's own document is never part of its watch set, otherwise
// writing the pin would change the digest it records.
func TestOwnDocumentIsExcluded(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "other.md"), []byte("x\n"), 0o644)
	src := "<!-- modus 0.1 -->\n\n- @fact Self.\n  - source: here\n  - watch: `*.md`\n"
	os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(src), 0o644)
	ctx, doc, _ := evaluateRepo(t, root, "2026-11-24")
	if got := doc.Statements[0].Tracking.Matched; got != 1 {
		t.Fatalf("matched %d files, want 1 (other.md only)", got)
	}
	out, _, err := ctx.Confirm(doc, []int{3}, false)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, "AGENTS.md"), out, 0o644)
	_, doc2, _ := evaluateRepo(t, root, "2026-11-24")
	if !doc2.Statements[0].Tracking.Has(StateUnchanged) {
		t.Errorf("states %v after confirm, want unchanged", doc2.Statements[0].Tracking.States)
	}
}

// In a git work tree, ignored files are not watched, and the result is the
// same as in a plain directory holding the same non-ignored files.
func TestGitModeIgnoresIgnoredFiles(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	want := loadTrackingCase(t)
	root := copyTree(t, filepath.Join(testdataDir, "tracking", "repo"))
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	os.MkdirAll(filepath.Join(root, "src", "build"), 0o755)
	os.WriteFile(filepath.Join(root, "src", "build", "out.txt"), []byte("generated\n"), 0o644)
	os.MkdirAll(filepath.Join(root, ".git", "info"), 0o755)
	os.WriteFile(filepath.Join(root, ".git", "info", "exclude"), []byte("build/\n"), 0o644)

	ctx, doc, diags := evaluateRepo(t, root, want.Today)
	if ctx.Mode != "git" {
		t.Fatalf("file listing mode = %q, want git", ctx.Mode)
	}
	checkTracking(t, doc, diags, want)

	// An untracked file that is not ignored does count.
	os.WriteFile(filepath.Join(root, "src", "new.txt"), []byte("new\n"), 0o644)
	_, doc2, _ := evaluateRepo(t, root, want.Today)
	if st := doc2.Statements[1]; !st.Tracking.Has(StateChanged) || st.Tracking.Matched != 4 {
		t.Errorf("after adding src/new.txt: states %v, matched %d; want changed, 4", st.Tracking.States, st.Tracking.Matched)
	}
}

// Naming one statement twice must not insert two pin lines.
func TestConfirmSameStatementTwice(t *testing.T) {
	want := loadTrackingCase(t)
	root := copyTree(t, filepath.Join(testdataDir, "tracking", "repo"))
	ctx, doc, _ := evaluateRepo(t, root, want.Today)
	out, done, err := ctx.Confirm(doc, []int{15, 15}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(done) != 1 {
		t.Errorf("got %d confirmations, want 1", len(done))
	}
	if n := strings.Count(string(out), "  - pin: "+want.Digests["docs/readme.txt"][:PinLength]); n != 1 {
		t.Errorf("pin line written %d times, want 1", n)
	}
}

// A statement with a field error is refused, and nothing is returned to write.
func TestConfirmRefusesStatementWithErrors(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644)
	src := "<!-- modus 0.1 -->\n\n- @fact X.\n  - source: a.txt\n  - watch: a.txt\n  - pin: not-hex\n"
	os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(src), 0o644)
	ctx, doc, _ := evaluateRepo(t, root, "2026-11-24")
	if out, _, err := ctx.Confirm(doc, []int{3}, false); err == nil || out != nil {
		t.Errorf("confirm of a statement with an invalid pin: err %v, output %q", err, out)
	}
}

// When the watch value continues on a second line, the pin goes after the
// whole field, not into the middle of it.
func TestConfirmAfterMultiLineWatch(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644)
	os.WriteFile(filepath.Join(root, "b.txt"), []byte("b\n"), 0o644)
	src := "<!-- modus 0.1 -->\n\n* @fact X.\n    * source: here\n    * watch: a.txt,\n      b.txt\n    * check: look\n"
	os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(src), 0o644)
	ctx, doc, _ := evaluateRepo(t, root, "2026-11-24")
	if got := doc.Statements[0].Tracking.Matched; got != 2 {
		t.Fatalf("matched %d files, want 2", got)
	}
	out, _, err := ctx.Confirm(doc, []int{3}, false)
	if err != nil {
		t.Fatal(err)
	}
	digest, _ := ctx.Digest([]string{"a.txt", "b.txt"})
	want := "<!-- modus 0.1 -->\n\n* @fact X.\n    * source: here\n    * watch: a.txt,\n      b.txt\n    * pin: " + digest[:PinLength] + "\n    * check: look\n"
	if string(out) != want {
		t.Errorf("got:\n%s\nwant:\n%s", out, want)
	}
}

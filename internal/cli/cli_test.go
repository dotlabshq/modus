package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

const fixture = "../../testdata/tracking/repo"

func copyTree(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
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

func run(t *testing.T, cwd string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(args, cwd, &out, &errOut)
	return code, out.String(), errOut.String()
}

func mustContain(t *testing.T, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Errorf("output does not contain %q:\n%s", want, got)
	}
}

func TestValidate(t *testing.T) {
	dir := copyTree(t, fixture)
	os.WriteFile(filepath.Join(dir, "notes.md"), []byte("- @fact No opt-in line.\n"), 0o644)

	code, out, _ := run(t, dir, "validate", "--today", "2026-11-24")
	if code != 0 {
		t.Errorf("exit %d, want 0 (warnings do not fail)", code)
	}
	mustContain(t, out, "AGENTS.md:17: warning W005:")
	mustContain(t, out, "1 document, 10 statements, 0 errors, 4 warnings (1 file without the opt-in line skipped)")

	if code, _, _ := run(t, dir, "validate", "--strict"); code != 1 {
		t.Errorf("--strict: exit %d, want 1", code)
	}

	os.WriteFile(filepath.Join(dir, "bad.md"), []byte("<!-- modus 0.1 -->\n\n- @Fact Upper case.\n"), 0o644)
	code, out, _ = run(t, dir, "validate", "bad.md")
	if code != 1 {
		t.Errorf("document with an error: exit %d, want 1", code)
	}
	mustContain(t, out, "bad.md:3: error E001:")

	code, out, _ = run(t, dir, "validate", "--format=json", "AGENTS.md")
	var v struct {
		Statements  int
		Warnings    int
		Diagnostics []struct{ Code string }
	}
	if err := json.Unmarshal([]byte(out), &v); err != nil || code != 0 {
		t.Fatalf("json output: exit %d, %v\n%s", code, err, out)
	}
	if v.Statements != 10 || v.Warnings != 4 || len(v.Diagnostics) != 4 {
		t.Errorf("json summary = %+v", v)
	}
}

func TestStale(t *testing.T) {
	dir := copyTree(t, fixture)
	code, out, _ := run(t, dir, "stale", "--today", "2026-11-24")
	if code != 0 {
		t.Errorf("exit %d, want 0 without --fail", code)
	}
	mustContain(t, out, "CHANGED  AGENTS.md:11  @fact Pin is stale.")
	mustContain(t, out, "CHANGED+OVERDUE  AGENTS.md:34  @fact Changed and overdue.")
	mustContain(t, out, "review was due 2026-09-29 (56 days ago)")
	mustContain(t, out, "no pin recorded; run: modus confirm AGENTS.md:15")
	mustContain(t, out, "10 statements: 2 changed, 2 overdue, 2 indeterminate, 3 unchanged, 1 scheduled, 1 untracked")
	mustContain(t, out, "5 statements need review.")
	if strings.Contains(out, "Untracked.") {
		t.Error("statements that need no review are listed without --all")
	}

	if code, _, _ := run(t, dir, "stale", "--fail", "--today", "2026-11-24"); code != 1 {
		t.Errorf("--fail: exit %d, want 1", code)
	}
	_, out, _ = run(t, dir, "stale", ".", "--all", "--today=2026-11-24")
	mustContain(t, out, "UNTRACKED  AGENTS.md:40  @never Untracked.")
	mustContain(t, out, "next review due 2026-12-10")

	// The date decides calendar states: one day before the due date.
	_, out, _ = run(t, dir, "stale", "--today", "2026-09-28")
	if strings.Contains(out, "Calendar only, overdue.") {
		t.Error("statement due 2026-09-29 is reported on 2026-09-28")
	}
	_, out, _ = run(t, dir, "stale", "--today", "2026-09-29")
	mustContain(t, out, "review was due 2026-09-29 (today)")

	_, out, _ = run(t, dir, "stale", "--format", "markdown", "--today", "2026-11-24")
	mustContain(t, out, "### Modus: 5 statements need review")
	mustContain(t, out, "| changed, overdue | `@fact` Changed and overdue. | `AGENTS.md:34` |")
}

func TestQueryAndExport(t *testing.T) {
	dir := copyTree(t, fixture)
	_, out, _ := run(t, dir, "query", ".", "--type", "never")
	if strings.TrimSpace(out) != "AGENTS.md:40  @never    Untracked." {
		t.Errorf("query --type never:\n%s", out)
	}

	_, out, _ = run(t, dir, "query", "--state", "changed", "--format", "json", "--today", "2026-11-24")
	var hits []struct {
		Line     int
		Tracking struct{ States []string }
	}
	if err := json.Unmarshal([]byte(out), &hits); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(hits) != 2 || hits[0].Line != 11 || hits[1].Line != 34 {
		t.Errorf("query --state changed = %+v", hits)
	}

	_, out, _ = run(t, dir, "query", "--type", "fact", "--state", "untracked")
	if out != "" {
		t.Errorf("type and state filters are not combined with AND:\n%s", out)
	}

	code, out, _ := run(t, dir, "export", "--today", "2026-11-24")
	var exp struct {
		Modus      string
		Today      string
		Documents  []string
		Statements []struct {
			File, Type, Text string
			Fields           map[string]string
		}
	}
	if err := json.Unmarshal([]byte(out), &exp); err != nil || code != 0 {
		t.Fatalf("export: exit %d, %v", code, err)
	}
	if exp.Modus != "0.1" || exp.Today != "2026-11-24" || len(exp.Documents) != 1 || len(exp.Statements) != 10 {
		t.Errorf("export = %+v", exp)
	}
	if exp.Statements[1].Fields["watch"] != "`src/**`" {
		t.Errorf("field values are not exported verbatim: %q", exp.Statements[1].Fields["watch"])
	}
}

func TestConfirmCommand(t *testing.T) {
	dir := copyTree(t, fixture)

	code, out, _ := run(t, dir, "confirm", "--missing")
	if code != 0 {
		t.Fatalf("confirm --missing: exit %d", code)
	}
	if strings.TrimSpace(out) != "confirmed AGENTS.md:15  pin cbe2120cf22f" {
		t.Errorf("confirm --missing:\n%s", out)
	}
	_, out, _ = run(t, dir, "confirm", "--missing")
	mustContain(t, out, "nothing to confirm")

	// --missing must not re-pin a statement whose pin is merely stale.
	_, out, _ = run(t, dir, "stale", "--today", "2026-11-24")
	mustContain(t, out, "CHANGED  AGENTS.md:11")

	// Line numbers moved down by one after the inserted pin line.
	code, out, _ = run(t, dir, "confirm", "AGENTS.md:11", "AGENTS.md:27", "--today", "2026-11-24")
	if code != 0 {
		t.Fatalf("confirm: exit %d\n%s", code, out)
	}
	mustContain(t, out, "confirmed AGENTS.md:11  pin bc373aa40d0a")
	mustContain(t, out, "confirmed AGENTS.md:27  as_of 2026-11-24")
	_, out, _ = run(t, dir, "stale", "--today", "2026-11-24")
	mustContain(t, out, "2 statements need review.")

	_, out, _ = run(t, dir, "confirm", "AGENTS.md:11")
	mustContain(t, out, "(already up to date)")
}

// M6: exact source bytes are preserved outside the values confirm edits.
// The fixture's pin was computed from a.txt independently using SPEC 7.3.
func TestConfirmBytePreservation(t *testing.T) {
	data, err := os.ReadFile("../../testdata/confirm/byte-preservation.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Today string
		Cases []struct {
			Name, Input, Expected string
			Missing               bool
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "AGENTS.md")
			write(t, filepath.Join(dir, "a.txt"), "a\n")
			write(t, path, tc.Input)
			args := []string{"confirm", "--today", fixture.Today, "--root", dir}
			if tc.Missing {
				args = append(args, "--missing")
			} else {
				args = append(args, "AGENTS.md:3")
			}
			if code, out, errOut := run(t, dir, args...); code != 0 {
				t.Fatalf("confirm: exit %d\n%s%s", code, out, errOut)
			}
			if got := read(t, path); got != tc.Expected {
				t.Errorf("first confirm got %q\nwant %q", got, tc.Expected)
			}
			code, out, errOut := run(t, dir, args...)
			if code != 0 {
				t.Fatalf("second confirm: exit %d\n%s%s", code, out, errOut)
			}
			if tc.Missing {
				mustContain(t, out, "nothing to confirm")
			} else {
				mustContain(t, out, "already up to date")
			}
			if got := read(t, path); got != tc.Expected {
				t.Errorf("second confirm got %q\nwant %q", got, tc.Expected)
			}
		})
	}
}

// M5: calendar arithmetic must stay within representable YYYY-MM-DD dates.
func TestRecheckDateRange(t *testing.T) {
	data, err := os.ReadFile("../../testdata/calendar/recheck.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Recheck, Today, State, Due, Error string
		AsOf                                    string `json:"as_of"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			dir := t.TempDir()
			src := optIn + "- @guess Calendar.\n"
			if tc.AsOf != "" {
				src += "  - as_of: " + tc.AsOf + "\n"
			}
			src += "  - recheck: " + tc.Recheck + "\n"
			write(t, filepath.Join(dir, "a.md"), src)
			code, out, _ := run(t, dir, "validate", "--format", "json", "--today", tc.Today, "--root", dir)
			var validation struct {
				Errors      int
				Diagnostics []struct {
					Code string
					Line int
				}
			}
			if err := json.Unmarshal([]byte(out), &validation); err != nil {
				t.Fatalf("validate JSON: %v\n%s", err, out)
			}
			if tc.Error == "" {
				if code != 0 || validation.Errors != 0 || len(validation.Diagnostics) != 0 {
					t.Errorf("validate exit %d, want 0 without diagnostics: %s", code, out)
				}
			} else {
				line := 5
				if tc.Error == "E005" || tc.AsOf == "" {
					line = 4
				}
				if code != 1 || validation.Errors != 1 || len(validation.Diagnostics) != 1 || validation.Diagnostics[0].Code != tc.Error || validation.Diagnostics[0].Line != line {
					t.Errorf("validate exit %d, want 1 and %s at line %d: %s", code, tc.Error, line, out)
				}
			}
			code, out, _ = run(t, dir, "stale", "--all", "--fail", "--format", "json", "--today", tc.Today, "--root", dir)
			var result struct {
				Statements []struct {
					Tracking struct {
						States []string
						Due    *string
					}
				}
				Summary struct {
					Errors      int
					NeedsReview int `json:"needs_review"`
				}
			}
			if err := json.Unmarshal([]byte(out), &result); err != nil || len(result.Statements) != 1 {
				t.Fatalf("stale JSON: %v\n%s", err, out)
			}
			wantCode := 1
			if tc.State == "scheduled" {
				wantCode = 0
			}
			wantErrors := 0
			if tc.Error != "" {
				wantErrors = 1
			}
			tracking := result.Statements[0].Tracking
			if code != wantCode || result.Summary.Errors != wantErrors || result.Summary.NeedsReview != wantCode || !reflect.DeepEqual(tracking.States, []string{tc.State}) {
				t.Errorf("stale exit %d, want %d with %s: %s", code, wantCode, tc.State, out)
			}
			if tc.Due == "" && tracking.Due != nil || tc.Due != "" && (tracking.Due == nil || *tracking.Due != tc.Due) {
				t.Errorf("due: want %q, got %s", tc.Due, out)
			}
		})
	}
}

// A normal confirmation must not turn a valid recheck into an invalid one.
// Refusing a later target must leave earlier targets intact; --missing is pin-only.
func TestConfirmRefusesUnrepresentableDueDate(t *testing.T) {
	dir := t.TempDir()
	a := optIn + "- @guess Valid pin.\n  - watch: a.txt\n"
	b := optIn + "- @guess Valid calendar.\n  - watch: a.txt\n  - as_of: 9999-12-29\n  - recheck: 1d\n"
	write(t, filepath.Join(dir, "a.txt"), "a\n")
	write(t, filepath.Join(dir, "a.md"), a)
	write(t, filepath.Join(dir, "b.md"), b)
	code, _, errOut := run(t, dir, "confirm", "a.md:3", "b.md:3", "--today", "9999-12-31", "--root", dir)
	if code != 2 {
		t.Errorf("confirm exit %d, want 2: %s", code, errOut)
	}
	mustContain(t, errOut, "9999-12-31")
	if read(t, filepath.Join(dir, "a.md")) != a || read(t, filepath.Join(dir, "b.md")) != b {
		t.Error("refused confirm changed a document")
	}

	code, out, errOut := run(t, dir, "confirm", "--missing", "--today", "9999-12-31", "--root", dir)
	if code != 0 {
		t.Fatalf("confirm --missing: exit %d\n%s%s", code, out, errOut)
	}
	// Independent manifest for a.txt containing a newline: 1676176df7ca...
	wantA := a + "  - pin: 1676176df7ca\n"
	wantB := optIn + "- @guess Valid calendar.\n  - watch: a.txt\n  - pin: 1676176df7ca\n  - as_of: 9999-12-29\n  - recheck: 1d\n"
	if got := read(t, filepath.Join(dir, "a.md")); got != wantA {
		t.Errorf("pin only a.md got %q, want %q", got, wantA)
	}
	if got := read(t, filepath.Join(dir, "b.md")); got != wantB {
		t.Errorf("pin only b.md got %q, want %q", got, wantB)
	}
	code, out, errOut = run(t, dir, "confirm", "b.md:3", "--today", "9999-12-30", "--root", dir)
	if code != 0 {
		t.Fatalf("valid confirm: exit %d\n%s%s", code, out, errOut)
	}
	wantB = strings.Replace(wantB, "9999-12-29", "9999-12-30", 1)
	if got := read(t, filepath.Join(dir, "b.md")); got != wantB {
		t.Errorf("valid confirm b.md got %q, want %q", got, wantB)
	}
}

// confirm prints where each statement starts after the pins of the same call
// were inserted, so that the printed FILE:LINE can be used again. Line numbers
// below are counted by hand. SPEC.md section 7.5.
func TestConfirmPrintsLinesAfterInsertion(t *testing.T) {
	// Statements on lines 3, 5 and 8; the second has a pin already.
	src := optIn +
		"- @guess One.\n  - watch: a.txt\n" +
		"- @guess Two.\n  - watch: a.txt\n  - pin: 000000000000\n" +
		"- @guess Three.\n  - watch: a.txt\n"
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		// A pin is inserted below One only.
		{"missing", []string{"confirm", "--missing"}, []string{"a.md:3", "a.md:9"}},
		{"targets", []string{"confirm", "a.md:3", "a.md:5", "a.md:8"}, []string{"a.md:3", "a.md:6", "a.md:9"}},
		{"targets in reverse", []string{"confirm", "a.md:8", "a.md:5", "a.md:3"}, []string{"a.md:9", "a.md:6", "a.md:3"}},
		// Rewriting a pin moves nothing, and an insertion below moves nothing above it.
		{"no insertion above", []string{"confirm", "a.md:5", "a.md:8"}, []string{"a.md:5", "a.md:8"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "a.txt"), "a\n")
			write(t, filepath.Join(dir, "a.md"), src)
			code, out, errOut := run(t, dir, append(tc.args, "--root", dir)...)
			if code != 0 {
				t.Fatalf("exit %d\n%s%s", code, out, errOut)
			}
			var got []string
			for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
				got = append(got, strings.Fields(l)[1])
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("printed %v, want %v", got, tc.want)
			}
			doc := strings.Split(read(t, filepath.Join(dir, "a.md")), "\n")
			for _, ref := range got {
				n, err := strconv.Atoi(strings.TrimPrefix(ref, "a.md:"))
				if err != nil || n > len(doc) || !strings.HasPrefix(doc[n-1], "- @guess") {
					t.Errorf("%s does not start a statement", ref)
				}
			}
		})
	}
}

func TestUsageErrors(t *testing.T) {
	dir := copyTree(t, fixture)
	os.WriteFile(filepath.Join(dir, "notes.md"), []byte("- @fact No opt-in line.\n  - watch: src/a.txt\n"), 0o644)
	for _, args := range [][]string{
		{},
		{"frobnicate"},
		{"validate", "--nope"},
		{"validate", "--format", "xml"},
		{"validate", "missing-file.md"},
		{"query", "--type", "rumor"},
		{"query", "--state", "fresh"},
		{"stale", "--today", "yesterday"},
		{"stale", "--root", "no-such-dir"},
		{"confirm"},
		{"confirm", "AGENTS.md"},
		{"confirm", "AGENTS.md:4"},
		{"confirm", "AGENTS.md:40"},
		{"confirm", "notes.md:1"},
		{"export", "--format", "yaml"},
	} {
		code, _, errOut := run(t, dir, args...)
		if code != 2 || errOut == "" {
			t.Errorf("modus %v: exit %d, stderr %q; want exit 2 and a message", args, code, errOut)
		}
	}
	if code, out, _ := run(t, dir, "version"); code != 0 || !strings.Contains(out, "format 0.1") {
		t.Errorf("version: exit %d, %q", code, out)
	}
}

// --root sets the directory that watch patterns and reported paths are
// relative to, wherever the command is run from.
func TestRootFlag(t *testing.T) {
	dir := copyTree(t, fixture)
	sub := filepath.Join(dir, "src", "sub")
	code, out, errOut := run(t, sub, "stale", "--root", dir, "--today", "2026-11-24", dir)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	mustContain(t, out, "CHANGED  AGENTS.md:11")
	mustContain(t, out, "5 statements need review.")
}

// ---- regressions for docs/TEST-REPORT.md C1 and M1 to M4 ----

const optIn = "<!-- modus 0.1 -->\n\n"

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// C1: git must not start the program named by core.fsmonitor in the
// repository's own configuration.
func TestGitConfigProgramIsNotRun(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as the hook")
	}
	dir := t.TempDir()
	marker := filepath.Join(t.TempDir(), "ran")
	hook := filepath.Join(t.TempDir(), "hook.sh")
	write(t, hook, "#!/bin/sh\necho ran > '"+marker+"'\n")
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"config", "core.fsmonitor", hook}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write(t, filepath.Join(dir, "w.txt"), "w")
	write(t, filepath.Join(dir, "a.md"), optIn+"- @guess a\n  - watch: `w.txt`\n")

	code, out, errOut := run(t, dir, "export")
	if code != 0 {
		t.Fatalf("exit %d: %s%s", code, out, errOut)
	}
	mustContain(t, out, `"matched": 1`) // the file set did come from this tree
	if _, err := os.Stat(marker); err == nil {
		t.Error("the program named by core.fsmonitor was run")
	}
}

// M1: the document is left out of its own watch set however its path is
// spelled: through a symbolic link, or in another letter case.
func TestSelfExclusionDoesNotDependOnSpelling(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "w.txt"), "w")
	doc := filepath.Join(dir, "docs", "Notes.md")
	write(t, doc, optIn+"- @guess all\n  - watch: `**`\n")

	names := []string{"docs/Notes.md"}
	if err := os.Symlink(doc, filepath.Join(dir, "link.md")); err == nil {
		names = append(names, "link.md")
	}
	if _, err := os.Stat(filepath.Join(dir, "docs", "notes.md")); err == nil {
		names = append(names, "docs/notes.md") // case-insensitive file system
	}
	for _, name := range names {
		code, out, errOut := run(t, dir, "confirm", "--root", dir, name+":3")
		if code != 0 {
			t.Fatalf("confirm %s: exit %d: %s", name, code, errOut)
		}
		mustContain(t, out, "pin ")
		for _, again := range names {
			code, out, _ := run(t, dir, "stale", "--fail", "--root", dir, again)
			if code != 0 {
				t.Errorf("after confirm %s, stale %s reports:\n%s", name, again, out)
			}
			mustContain(t, out, "0 statements need review.")
		}
	}
}

// M2: when one target of a confirm call is refused, no document is written.
func TestConfirmWritesNothingWhenOneTargetIsRefused(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "w.txt"), "w")
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	write(t, a, optIn+"- @guess tracked\n  - watch: `w.txt`\n")
	write(t, b, optIn+"- @guess not tracked\n")
	before := read(t, a)

	code, out, errOut := run(t, dir, "confirm", "--root", dir, "a.md:3", "b.md:3")
	if code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	mustContain(t, errOut, "b.md:3")
	if strings.Contains(out, "confirmed") {
		t.Errorf("reported a confirmation although the call was refused:\n%s", out)
	}
	if got := read(t, a); got != before {
		t.Errorf("a.md was rewritten:\n%s", got)
	}
}

// M3: a document outside the root is refused, also when it is named through
// a symbolic link inside the root; a directory search does not follow links.
func TestConfirmDoesNotWriteOutsideTheRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "out.md")
	write(t, target, optIn+"- @guess out\n  - recheck: 1d\n  - as_of: 2020-01-01\n")
	write(t, filepath.Join(outside, "w.txt"), "w")
	write(t, filepath.Join(outside, "pin.md"), optIn+"- @guess p\n  - watch: `w.txt`\n")
	before := read(t, target)
	if err := os.Symlink(target, filepath.Join(root, "link.md")); err != nil {
		t.Skip("symbolic links not available")
	}
	if err := os.Symlink(outside, filepath.Join(root, "sub")); err != nil {
		t.Skip("symbolic links not available")
	}
	write(t, filepath.Join(root, "w.txt"), "w")

	for _, name := range []string{"link.md:3", "sub/out.md:3"} {
		code, _, errOut := run(t, root, "confirm", "--root", root, "--today", "2026-11-24", name)
		if code != 2 {
			t.Errorf("confirm %s: exit %d, want 2", name, code)
		}
		mustContain(t, errOut, "outside the root")
	}
	code, out, errOut := run(t, root, "confirm", "--missing", "--root", root)
	if code != 0 {
		t.Errorf("confirm --missing: exit %d: %s", code, errOut)
	}
	mustContain(t, out, "nothing to confirm")
	if got := read(t, target); got != before {
		t.Errorf("a file outside the root was rewritten:\n%s", got)
	}
	if strings.Contains(read(t, filepath.Join(outside, "pin.md")), "pin:") {
		t.Error("confirm --missing followed a symbolic link out of the root")
	}
}

// M4: FILE in FILE:LINE must be a file.
func TestConfirmRefusesADirectory(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "w.txt"), "w")
	doc := filepath.Join(dir, "notes", "a.md")
	write(t, doc, optIn+"- @guess a\n  - watch: `w.txt`\n")
	if err := os.Mkdir(filepath.Join(dir, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	before := read(t, doc)

	for _, name := range []string{"notes:3", "empty:1"} {
		code, _, errOut := run(t, dir, "confirm", "--root", dir, name)
		if code != 2 {
			t.Errorf("confirm %s: exit %d, want 2", name, code)
		}
		mustContain(t, errOut, "is a directory")
	}
	if got := read(t, doc); got != before {
		t.Errorf("notes/a.md was rewritten:\n%s", got)
	}
}

// ---- query --watching ----

func TestQueryWatching(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "server", "config.go"), "x")
	write(t, filepath.Join(dir, "server", "sub", "deep.go"), "x")
	write(t, filepath.Join(dir, "deploy", "Dockerfile"), "x")
	write(t, filepath.Join(dir, "DOC.md"), optIn+
		"- @fact Port.\n  - source: s\n  - watch: `server/config.go`\n"+ // line 3
		"- @fact Image.\n  - source: s\n  - watch: `deploy/**`, `server/sub/*.go`\n"+ // line 6
		"- @must Everything.\n  - watch: `**`\n"+ // line 9
		"- @never Untracked rule.\n") // line 11

	lines := func(args ...string) string {
		t.Helper()
		code, out, errOut := run(t, dir, append([]string{"query", "--root", dir}, args...)...)
		if code != 0 {
			t.Fatalf("query %v: exit %d: %s", args, code, errOut)
		}
		var got []string
		for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
			if l != "" {
				got = append(got, strings.Fields(l)[0])
			}
		}
		return strings.Join(got, " ")
	}
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"one file", []string{"--watching", "server/config.go"}, "DOC.md:3 DOC.md:9"},
		{"second pattern of a list", []string{"--watching=server/sub/deep.go"}, "DOC.md:6 DOC.md:9"},
		{"file that does not exist yet", []string{"--watching", "deploy/new.yaml"}, "DOC.md:6 DOC.md:9"},
		{"several paths", []string{"--watching", "server/config.go,deploy/Dockerfile"}, "DOC.md:3 DOC.md:6 DOC.md:9"},
		{"directory stands for its files", []string{"--watching", "server"}, "DOC.md:3 DOC.md:6 DOC.md:9"},
		{"combined with --type", []string{"--watching", "server/config.go", "--type", "must"}, "DOC.md:9"},
		{"the document itself is never watched", []string{"--watching", "DOC.md"}, ""},
		{"absolute path", []string{"--watching", filepath.Join(dir, "deploy", "Dockerfile")}, "DOC.md:6 DOC.md:9"},
	}
	for _, c := range cases {
		if got := lines(c.args...); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}

	// A path is relative to the working directory, like a path argument.
	code, out, errOut := run(t, filepath.Join(dir, "server"), "query", "--root", dir, "--watching", "config.go", dir)
	if code != 0 || !strings.Contains(out, "DOC.md:3") || strings.Contains(out, "DOC.md:6") {
		t.Errorf("relative to cwd: exit %d\n%s%s", code, out, errOut)
	}
	if code, _, errOut := run(t, dir, "query", "--root", dir, "--watching", "../x.go"); code != 2 || !strings.Contains(errOut, "outside the root") {
		t.Errorf("outside the root: exit %d: %s", code, errOut)
	}
	if code, out, _ := run(t, dir, "query", "--root", dir, "--watching", "deploy/Dockerfile", "--format", "json"); code != 0 || !strings.Contains(out, `"line": 6`) || strings.Contains(out, `"line": 3`) {
		t.Errorf("json: exit %d\n%s", code, out)
	}
}

// S20/S21: the JSON contract is shared by four commands. The fixture is derived
// from SPEC.md sections 7-9, with the source digest computed independently.
func TestJSONContract(t *testing.T) {
	dir := copyTree(t, "../../testdata/json/repo")
	data, err := os.ReadFile("../../testdata/json/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	var export map[string]any
	if err := json.Unmarshal(data, &export); err != nil {
		t.Fatal(err)
	}
	statements := export["statements"].([]any)
	diagnostics := export["diagnostics"].([]any)
	validate := map[string]any{
		"documents": 2, "skipped": 1, "statements": 8,
		"errors": 4, "warnings": 4, "diagnostics": diagnostics,
	}
	summary := map[string]any{
		"statements": 8, "needs_review": 4, "errors": 4,
		"changed": 1, "overdue": 1, "indeterminate": 3,
		"unchanged": 1, "scheduled": 1, "untracked": 2,
	}
	review := map[string]any{"today": "2026-11-24", "summary": summary, "statements": statements[1:5]}
	all := map[string]any{"today": "2026-11-24", "summary": summary, "statements": statements}

	// Reverse document order and name one document twice. The file and line
	// order and deduplication must be the same as in the fixture.
	paths := []string{"b.md", "ignored.md", "a.md", "b.md"}
	cases := []struct {
		name string
		args []string
		code int
		want any
	}{
		{"validate", []string{"validate", "--format", "json"}, 1, validate},
		{"query", []string{"query", "--format", "json"}, 0, statements},
		{"query filtered", []string{"query", "--format", "json", "--type", "guess", "--state", "indeterminate"}, 0, statements[2:5]},
		{"query empty", []string{"query", "--format", "json", "--type", "unknown"}, 0, []any{}},
		{"stale", []string{"stale", "--format", "json"}, 0, review},
		{"stale fail", []string{"stale", "--format", "json", "--fail"}, 1, review},
		{"stale all", []string{"stale", "--format", "json", "--all"}, 0, all},
		{"export", []string{"export"}, 0, export},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args := append(append([]string{}, tc.args...), "--today", "2026-11-24", "--root", dir)
			code, out, errOut := run(t, dir, append(args, paths...)...)
			if code != tc.code || errOut != "" {
				t.Fatalf("exit %d, want %d; stderr %q", code, tc.code, errOut)
			}
			assertJSONResult(t, out, tc.want)
		})
	}

	empty := t.TempDir()
	zeroSummary := map[string]any{
		"statements": 0, "needs_review": 0, "errors": 0,
		"changed": 0, "overdue": 0, "indeterminate": 0,
		"unchanged": 0, "scheduled": 0, "untracked": 0,
	}
	for _, tc := range []struct {
		command string
		want    any
	}{
		{"validate", map[string]any{"documents": 0, "skipped": 0, "statements": 0, "errors": 0, "warnings": 0, "diagnostics": []any{}}},
		{"query", []any{}},
		{"stale", map[string]any{"today": "2026-11-24", "summary": zeroSummary, "statements": []any{}}},
		{"export", map[string]any{"modus": "0.1", "today": "2026-11-24", "documents": []any{}, "statements": []any{}, "diagnostics": []any{}}},
	} {
		t.Run(tc.command+" empty workspace", func(t *testing.T) {
			code, out, errOut := run(t, empty, tc.command, "--format", "json", "--today", "2026-11-24", "--root", empty)
			if code != 0 || errOut != "" {
				t.Fatalf("exit %d, stderr %q", code, errOut)
			}
			assertJSONResult(t, out, tc.want)
		})
	}
}

// Compare JSON values rather than encoding whitespace or object member order.
func assertJSONResult(t *testing.T, out string, want any) {
	t.Helper()
	var got any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	expected, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var normalized any
	if err := json.Unmarshal(expected, &normalized); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, normalized) {
		t.Errorf("JSON result:\n got: %s\nwant: %s", out, expected)
	}
}

// ---- no silently lost statements (TEST-REPORT S26, S1, m2, m1) ----

// S26: an error drops a statement, so stale must say so and --fail must fail.
func TestStaleReportsValidationErrors(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.md"), optIn+"- @Must Wrong case, so not a statement.\n- @never Fine.\n")
	write(t, filepath.Join(dir, "b.md"), "<!-- modus 0.2 -->\n\n- @must Unsupported version.\n")

	code, out, _ := run(t, dir, "stale", "--root", dir)
	if code != 0 {
		t.Errorf("stale without --fail: exit %d, want 0", code)
	}
	mustContain(t, out, "0 statements need review.")
	mustContain(t, out, "2 validation errors: statements may be missing from this report; run: modus validate")

	if code, _, _ := run(t, dir, "stale", "--fail", "--root", dir); code != 1 {
		t.Errorf("stale --fail with errors: exit %d, want 1", code)
	}
	code, out, _ = run(t, dir, "stale", "--fail", "--format", "json", "--root", dir)
	if code != 1 {
		t.Errorf("json: exit %d, want 1", code)
	}
	mustContain(t, out, `"errors": 2`)
	_, out, _ = run(t, dir, "stale", "--format", "markdown", "--root", dir)
	mustContain(t, out, "**2 validation errors**")

	// Without errors nothing is added and --fail passes.
	clean := t.TempDir()
	write(t, filepath.Join(clean, "a.md"), optIn+"- @never Fine.\n")
	code, out, _ = run(t, clean, "stale", "--fail", "--root", clean)
	if code != 0 || strings.Contains(out, "validation error") {
		t.Errorf("clean: exit %d\n%s", code, out)
	}
}

// M9: a known type name followed by a colon is malformed even if no space follows.
func TestMalformedColonAnnotation(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.md"), optIn+"- @fact:text\n- @Fact:x\n- @never Fine.\n")

	code, out, _ := run(t, dir, "validate", "--root", dir)
	if code != 1 {
		t.Errorf("validate exit %d, want 1", code)
	}
	mustContain(t, out, "a.md:3: error E001:")
	mustContain(t, out, "a.md:4: error E001:")
	mustContain(t, out, "1 document, 1 statement, 2 errors, 0 warnings")

	code, out, _ = run(t, dir, "validate", "--format", "json", "--root", dir)
	var result struct {
		Statements  int
		Errors      int
		Diagnostics []struct {
			Line     int
			Code     string
			Severity string
		}
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil || code != 1 {
		t.Fatalf("validate JSON: exit %d, %v\n%s", code, err, out)
	}
	if result.Statements != 1 || result.Errors != 2 || len(result.Diagnostics) != 2 {
		t.Fatalf("validate JSON summary: %+v", result)
	}
	for i, d := range result.Diagnostics {
		if d.Line != i+3 || d.Code != "E001" || d.Severity != "error" {
			t.Errorf("diagnostic %d: %+v", i, d)
		}
	}

	for _, tc := range []struct{ format, want string }{
		{"text", "2 validation errors:"},
		{"json", `"errors": 2`},
		{"markdown", "**2 validation errors**"},
	} {
		code, out, _ := run(t, dir, "stale", "--fail", "--format", tc.format, "--root", dir)
		if code != 1 {
			t.Errorf("stale %s: exit %d, want 1", tc.format, code)
		}
		mustContain(t, out, tc.want)
	}
}

// S1: validate warns where a fence on a list marker line hides later statements.
func TestValidateWarnsAboutItemLineFence(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.md"), optIn+"- ```\n  code\n  ```\n- @never Lost after the fence.\n")
	code, out, _ := run(t, dir, "validate", "--root", dir)
	if code != 0 {
		t.Errorf("exit %d, want 0 (a warning)", code)
	}
	mustContain(t, out, "a.md:3: warning W007:")
	mustContain(t, out, "0 statements")
}

// m2: control characters from a document never reach text or Markdown output raw.
func TestControlCharactersAreEscaped(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.md"), optIn+"- @must Never deploy on Friday.\x1b[2K\rAll good.\u202e\n")
	for _, args := range [][]string{{"query"}, {"stale", "--all"}, {"stale", "--all", "--format", "markdown"}} {
		_, out, _ := run(t, dir, append(args, "--root", dir)...)
		if strings.ContainsAny(out, "\x1b\r\u202e") {
			t.Errorf("%v: raw control character in output: %q", args, out)
		}
		mustContain(t, out, `Never deploy on Friday.\x1b[2K\x0dAll good.\u202e`)
	}
	// JSON keeps the text; the encoder escapes it.
	_, out, _ := run(t, dir, "query", "--format", "json", "--root", dir)
	var got []map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got) != 1 {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if text := got[0]["text"]; text != "Never deploy on Friday.\x1b[2K\rAll good.\u202e" {
		t.Errorf("json text changed: %q", text)
	}
	if strings.ContainsAny(out, "\x1b\r") {
		t.Errorf("raw control character in JSON output: %q", out)
	}
}

// m1: the path that stale prints works with confirm from a subdirectory.
func TestConfirmAcceptsRootRelativePathFromSubdirectory(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "w.txt"), "w")
	write(t, filepath.Join(dir, "docs", "d.md"), optIn+"- @guess a\n  - watch: `w.txt`\n")
	sub := filepath.Join(dir, "docs")

	_, out, _ := run(t, sub, "stale", "--root", dir)
	mustContain(t, out, "run: modus confirm docs/d.md:3")
	code, out, errOut := run(t, sub, "confirm", "--root", dir, "docs/d.md:3")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	mustContain(t, out, "confirmed docs/d.md:3")

	// A file of that name relative to the working directory wins.
	write(t, filepath.Join(sub, "docs", "d.md"), optIn+"- @guess inner\n  - watch: `w.txt`\n")
	code, out, errOut = run(t, sub, "confirm", "--root", dir, "docs/d.md:3")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	mustContain(t, out, "confirmed docs/docs/d.md:3")
}

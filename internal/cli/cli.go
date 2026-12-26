// Package cli implements the modus command line.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"modus/internal/modus"
	"unicode/utf8"
)

// ToolVersion is the version of this program. The document format version
// is modus.Version.
const ToolVersion = "0.1.0"

// Exit codes.
const (
	exitOK       = 0
	exitFindings = 1 // validate found errors, or stale --fail found work
	exitUsage    = 2 // bad arguments or an I/O failure
)

const usage = `modus ` + ToolVersion + ` - typed, trackable statements in Markdown (format ` + modus.Version + `)

Usage:
  modus validate [--strict] [--format text|json] [paths...]
  modus query    [--type T,...] [--state S,...] [--watching PATH,...] [--format text|json] [paths...]
  modus stale    [--all] [--fail] [--format text|json|markdown] [paths...]
  modus confirm  FILE:LINE [FILE:LINE...]
  modus confirm  --missing [paths...]
  modus export   [paths...]
  modus version

Paths are Markdown files or directories (default: the current directory).
Only documents that start with <!-- modus 0.1 --> are read.

Common flags:
  --root DIR     directory that watch patterns are relative to
                 (default: the enclosing git work tree, else the current directory)
  --today DATE   evaluation date, YYYY-MM-DD (default: today's date in UTC)

Exit status: 0 success, 1 findings (validate errors, or stale --fail), 2 usage or I/O error.
See SPEC.md for the format.
`

type options struct {
	strict, fail, missing, all bool
	format, types, states      string
	watching                   string
	today, root                string
	args                       []string
}

func parseArgs(args []string) (*options, error) {
	o := &options{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			o.args = append(o.args, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			o.args = append(o.args, a)
			continue
		}
		name := strings.TrimLeft(a, "-")
		value, hasValue := "", false
		if eq := strings.Index(name, "="); eq >= 0 {
			name, value, hasValue = name[:eq], name[eq+1:], true
		}
		switch name {
		case "strict", "fail", "missing", "all":
			if hasValue {
				return nil, fmt.Errorf("--%s takes no value", name)
			}
			switch name {
			case "strict":
				o.strict = true
			case "fail":
				o.fail = true
			case "missing":
				o.missing = true
			case "all":
				o.all = true
			}
		case "format", "type", "state", "watching", "today", "root":
			if !hasValue {
				if i+1 >= len(args) {
					return nil, fmt.Errorf("--%s needs a value", name)
				}
				i++
				value = args[i]
			}
			switch name {
			case "format":
				o.format = value
			case "type":
				o.types = value
			case "state":
				o.states = value
			case "watching":
				o.watching = value
			case "today":
				o.today = value
			case "root":
				o.root = value
			}
		default:
			return nil, fmt.Errorf("unknown flag %s", a)
		}
	}
	return o, nil
}

// Run executes one modus command and returns the process exit status.
func Run(args []string, cwd string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
	case "version", "--version":
		fmt.Fprintf(stdout, "modus %s (format %s)\n", ToolVersion, modus.Version)
		return exitOK
	}
	o, err := parseArgs(args[1:])
	if err != nil {
		fmt.Fprintf(stderr, "modus: %v\n", err)
		return exitUsage
	}
	// Text and Markdown output carry text from documents and file names.
	// Control characters in it could hide or rewrite what a terminal shows,
	// so they are printed in a visible escaped form. JSON escapes its own.
	if o.format != "json" && args[0] != "export" {
		stdout = safeWriter{stdout}
	}
	stderr = safeWriter{stderr}
	var code int
	switch args[0] {
	case "validate":
		code, err = cmdValidate(o, cwd, stdout)
	case "query":
		code, err = cmdQuery(o, cwd, stdout)
	case "stale":
		code, err = cmdStale(o, cwd, stdout)
	case "confirm":
		code, err = cmdConfirm(o, cwd, stdout)
	case "export":
		code, err = cmdExport(o, cwd, stdout)
	default:
		err = fmt.Errorf("unknown command %q; run \"modus help\"", args[0])
	}
	if err != nil {
		fmt.Fprintf(stderr, "modus: %v\n", err)
		return exitUsage
	}
	return code
}

// workspace is everything a command reads.
type workspace struct {
	ctx        *modus.Context
	docs       []*modus.Document // opted-in documents only
	abs        map[string]string // root-relative path -> path on disk
	skipped    int               // documents without the opt-in line
	statements []*modus.Statement
	diags      []modus.Diagnostic
}

func newContext(o *options, cwd string) (*modus.Context, error) {
	root := o.root
	if root != "" {
		if !filepath.IsAbs(root) {
			root = filepath.Join(cwd, root)
		}
		root = filepath.Clean(root)
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("--root %s is not a directory", o.root)
		}
	} else if root = modus.FindRoot(cwd); root == "" {
		root = cwd
	}
	today := time.Now().UTC()
	if o.today != "" {
		t, err := time.Parse("2006-01-02", o.today)
		if err != nil {
			return nil, fmt.Errorf("--today must be YYYY-MM-DD, got %q", o.today)
		}
		today = t
	}
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	return modus.NewContext(root, today), nil
}

func load(o *options, cwd string, paths []string) (*workspace, error) {
	ctx, err := newContext(o, cwd)
	if err != nil {
		return nil, err
	}
	refs, err := modus.DiscoverDocs(paths, cwd, ctx.Root)
	if err != nil {
		return nil, err
	}
	w := &workspace{ctx: ctx, abs: map[string]string{}}
	for _, ref := range refs {
		src, err := os.ReadFile(ref.Abs)
		if err != nil {
			return nil, err
		}
		doc := modus.Parse(ref.Rel, src)
		if !doc.OptedIn {
			w.skipped++
			continue
		}
		w.docs = append(w.docs, doc)
		w.abs[ref.Rel] = ref.Abs
		w.diags = append(w.diags, doc.Diagnostics...)
		for _, st := range doc.Statements {
			d, err := ctx.Evaluate(st)
			if err != nil {
				return nil, err
			}
			w.diags = append(w.diags, d...)
			w.statements = append(w.statements, st)
		}
	}
	sort.SliceStable(w.diags, func(i, j int) bool {
		a, b := w.diags[i], w.diags[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Code < b.Code
	})
	return w, nil
}

func writeJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return strconv.Itoa(n) + " " + word + "s"
}

// ---- validate ----

func cmdValidate(o *options, cwd string, out io.Writer) (int, error) {
	w, err := load(o, cwd, o.args)
	if err != nil {
		return 0, err
	}
	nerr, nwarn := 0, 0
	for _, d := range w.diags {
		if d.Severity == modus.SevError {
			nerr++
		} else {
			nwarn++
		}
	}
	switch o.format {
	case "", "text":
		for _, d := range w.diags {
			fmt.Fprintf(out, "%s:%d: %s %s: %s\n", d.File, d.Line, d.Severity, d.Code, d.Message)
		}
		if len(w.diags) > 0 {
			fmt.Fprintln(out)
		}
		fmt.Fprintf(out, "%s, %s, %s, %s", plural(len(w.docs), "document"), plural(len(w.statements), "statement"), plural(nerr, "error"), plural(nwarn, "warning"))
		if w.skipped > 0 {
			fmt.Fprintf(out, " (%s without the opt-in line skipped)", plural(w.skipped, "file"))
		}
		fmt.Fprintln(out)
	case "json":
		diags := w.diags
		if diags == nil {
			diags = []modus.Diagnostic{}
		}
		err = writeJSON(out, map[string]any{
			"documents":   len(w.docs),
			"skipped":     w.skipped,
			"statements":  len(w.statements),
			"errors":      nerr,
			"warnings":    nwarn,
			"diagnostics": diags,
		})
		if err != nil {
			return 0, err
		}
	default:
		return 0, fmt.Errorf("validate: unknown format %q (text or json)", o.format)
	}
	if nerr > 0 || (o.strict && nwarn > 0) {
		return exitFindings, nil
	}
	return exitOK, nil
}

// ---- query ----

func parseList(value string, allowed []string, what string) (map[string]bool, error) {
	if value == "" {
		return nil, nil
	}
	set := map[string]bool{}
	for _, v := range strings.Split(value, ",") {
		v = strings.TrimSpace(v)
		ok := false
		for _, a := range allowed {
			if a == v {
				ok = true
			}
		}
		if !ok {
			return nil, fmt.Errorf("unknown %s %q (one of: %s)", what, v, strings.Join(allowed, ", "))
		}
		set[v] = true
	}
	return set, nil
}

func cmdQuery(o *options, cwd string, out io.Writer) (int, error) {
	types, err := parseList(o.types, modus.Types, "type")
	if err != nil {
		return 0, err
	}
	states, err := parseList(o.states, modus.States, "state")
	if err != nil {
		return 0, err
	}
	w, err := load(o, cwd, o.args)
	if err != nil {
		return 0, err
	}
	var watching []string
	if o.watching != "" {
		if watching, err = watchingPaths(o.watching, cwd, w.ctx); err != nil {
			return 0, err
		}
	}
	hits := []*modus.Statement{}
	for _, st := range w.statements {
		if types != nil && !types[st.Type] {
			continue
		}
		if o.watching != "" {
			match := false
			for _, path := range watching {
				if st.Watches(path) {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}
		if states != nil {
			match := false
			for _, s := range st.Tracking.States {
				if states[s] {
					match = true
				}
			}
			if !match {
				continue
			}
		}
		hits = append(hits, st)
	}
	switch o.format {
	case "", "text":
		width := 0
		for _, st := range hits {
			if n := len(st.File) + 1 + len(strconv.Itoa(st.Line)); n > width {
				width = n
			}
		}
		for _, st := range hits {
			loc := st.File + ":" + strconv.Itoa(st.Line)
			fmt.Fprintf(out, "%-*s  @%-8s %s\n", width, loc, st.Type, st.Text)
		}
	case "json":
		if err := writeJSON(out, hits); err != nil {
			return 0, err
		}
	default:
		return 0, fmt.Errorf("query: unknown format %q (text or json)", o.format)
	}
	return exitOK, nil
}

// watchingPaths turns the value of --watching into root-relative paths. A
// path is read like a path argument: relative to the working directory, or
// absolute. It need not exist. An existing directory stands for the files of
// the file set below it.
func watchingPaths(value, cwd string, ctx *modus.Context) ([]string, error) {
	var out []string
	for _, raw := range strings.Split(value, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return nil, errors.New("query: --watching needs a path")
		}
		abs := raw
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(cwd, raw)
		}
		rel, err := filepath.Rel(ctx.Root, filepath.Clean(abs))
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("query: --watching %s is outside the root %s", raw, ctx.Root)
		}
		rel = filepath.ToSlash(rel)
		info, statErr := os.Stat(abs)
		if statErr != nil || !info.IsDir() {
			out = append(out, rel)
			continue
		}
		files, err := ctx.Files()
		if err != nil {
			return nil, err
		}
		prefix := rel + "/"
		if rel == "." {
			prefix = ""
		}
		for _, f := range files {
			if strings.HasPrefix(f, prefix) {
				out = append(out, f)
			}
		}
	}
	return out, nil
}

// ---- stale ----

func reviewLabel(st *modus.Statement) string {
	return strings.ToUpper(strings.Join(st.Tracking.States, "+"))
}

// details explains each state of a statement, one line per state.
func details(st *modus.Statement, today time.Time) []string {
	t := st.Tracking
	short := func(s string) string {
		if len(s) > modus.PinLength {
			return s[:modus.PinLength]
		}
		return s
	}
	var out []string
	for _, s := range t.States {
		switch s {
		case modus.StateChanged:
			out = append(out, fmt.Sprintf("watched files changed: %s (%s); pin %s, now %s", st.Fields["watch"], plural(t.Matched, "file"), short(t.Pin), short(t.Digest)))
		case modus.StateUnchanged:
			out = append(out, fmt.Sprintf("watched files unchanged: %s (%s)", st.Fields["watch"], plural(t.Matched, "file")))
		case modus.StateOverdue:
			due, _ := time.Parse("2006-01-02", t.Due)
			days := int(today.Sub(due).Hours() / 24)
			ago := plural(days, "day") + " ago"
			if days == 0 {
				ago = "today"
			}
			out = append(out, fmt.Sprintf("review was due %s (%s)", t.Due, ago))
		case modus.StateScheduled:
			out = append(out, "next review due "+t.Due)
		case modus.StateIndeterminate:
			out = append(out, t.Reason)
		}
	}
	return out
}

func cmdStale(o *options, cwd string, out io.Writer) (int, error) {
	w, err := load(o, cwd, o.args)
	if err != nil {
		return 0, err
	}
	counts := map[string]int{}
	review := 0
	shown := []*modus.Statement{}
	for _, st := range w.statements {
		for _, s := range st.Tracking.States {
			counts[s]++
		}
		if st.Tracking.NeedsReview() {
			review++
		}
		if o.all || st.Tracking.NeedsReview() {
			shown = append(shown, st)
		}
	}
	today := w.ctx.Today
	// An error drops a statement or a whole document, so this report may be
	// missing statements. Say so, and let --fail catch it. SPEC.md section 9.
	errCount := 0
	for _, d := range w.diags {
		if d.Severity == modus.SevError {
			errCount++
		}
	}
	const errHint = "statements may be missing from this report; run: modus validate"

	switch o.format {
	case "", "text":
		for _, st := range shown {
			fmt.Fprintf(out, "%s  %s:%d  @%s %s\n", reviewLabel(st), st.File, st.Line, st.Type, st.Text)
			for _, d := range details(st, today) {
				fmt.Fprintf(out, "    %s\n", d)
			}
		}
		if len(shown) > 0 {
			fmt.Fprintln(out)
		}
		var parts []string
		for _, s := range modus.States {
			if counts[s] > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", counts[s], s))
			}
		}
		line := plural(len(w.statements), "statement")
		if len(parts) > 0 {
			line += ": " + strings.Join(parts, ", ")
		}
		fmt.Fprintln(out, line)
		if review == 1 {
			fmt.Fprintln(out, "1 statement needs review.")
		} else {
			fmt.Fprintf(out, "%d statements need review.\n", review)
		}
		if errCount > 0 {
			fmt.Fprintf(out, "%s: %s\n", plural(errCount, "validation error"), errHint)
		}
	case "json":
		summary := map[string]int{"statements": len(w.statements), "needs_review": review, "errors": errCount}
		for _, s := range modus.States {
			summary[s] = counts[s]
		}
		err := writeJSON(out, map[string]any{
			"today":      today.Format("2006-01-02"),
			"summary":    summary,
			"statements": shown,
		})
		if err != nil {
			return 0, err
		}
	case "markdown":
		if review == 0 {
			fmt.Fprintln(out, "### Modus: no statements need review")
		} else if review == 1 {
			fmt.Fprintln(out, "### Modus: 1 statement needs review")
		} else {
			fmt.Fprintf(out, "### Modus: %d statements need review\n", review)
		}
		if errCount > 0 {
			fmt.Fprintln(out)
			fmt.Fprintf(out, "**%s**: %s\n", plural(errCount, "validation error"), errHint)
		}
		if len(shown) > 0 {
			fmt.Fprintln(out)
			fmt.Fprintln(out, "| State | Statement | Location | Detail |")
			fmt.Fprintln(out, "| --- | --- | --- | --- |")
			esc := func(s string) string { return strings.ReplaceAll(s, "|", "\\|") }
			for _, st := range shown {
				fmt.Fprintf(out, "| %s | `@%s` %s | `%s:%d` | %s |\n",
					strings.Join(st.Tracking.States, ", "), st.Type, esc(st.Text), st.File, st.Line,
					esc(strings.Join(details(st, today), "; ")))
			}
		}
		fmt.Fprintln(out)
		fmt.Fprintln(out, "_Modus reports that a statement should be reviewed. It does not decide whether the statement is true._")
	default:
		return 0, fmt.Errorf("stale: unknown format %q (text, json or markdown)", o.format)
	}
	if o.fail && (review > 0 || errCount > 0) {
		return exitFindings, nil
	}
	return exitOK, nil
}

// ---- confirm ----

func cmdConfirm(o *options, cwd string, out io.Writer) (int, error) {
	targets := map[string][]int{} // root-relative file -> statement lines
	var order []string
	var w *workspace
	var err error

	if o.missing {
		if w, err = load(o, cwd, o.args); err != nil {
			return 0, err
		}
		for _, st := range w.statements {
			_, hasWatch := st.Fields["watch"]
			_, hasPin := st.Fields["pin"]
			if hasWatch && !hasPin && !st.HasErrors() && st.Tracking.Matched > 0 && st.Tracking.Digest != "" {
				if _, seen := targets[st.File]; !seen {
					order = append(order, st.File)
				}
				targets[st.File] = append(targets[st.File], st.Line)
			}
		}
	} else {
		if len(o.args) == 0 {
			return 0, errors.New("confirm: name statements as FILE:LINE, or use --missing")
		}
		rootCtx, err := newContext(o, cwd)
		if err != nil {
			return 0, err
		}
		var files []string
		lines := map[string][]int{}
		for _, a := range o.args {
			i := strings.LastIndex(a, ":")
			if i <= 0 {
				return 0, fmt.Errorf("confirm: %q is not FILE:LINE", a)
			}
			n, convErr := strconv.Atoi(a[i+1:])
			if convErr != nil || n < 1 {
				return 0, fmt.Errorf("confirm: %q is not FILE:LINE", a)
			}
			// FILE is relative to the working directory. The tool prints
			// root-relative paths, so when no such file exists there, the
			// same name is tried below the root. SPEC.md section 7.5.
			name := a[:i]
			if !filepath.IsAbs(name) {
				if _, statErr := os.Stat(filepath.Join(cwd, name)); statErr != nil {
					if fromRoot := filepath.Join(rootCtx.Root, name); fileExists(fromRoot) {
						name = fromRoot
					}
				}
			}
			if _, seen := lines[name]; !seen {
				files = append(files, name)
			}
			lines[name] = append(lines[name], n)
		}
		// FILE names one document. A directory would make the tool pick a
		// file the user did not name.
		for _, f := range files {
			abs := f
			if !filepath.IsAbs(abs) {
				abs = filepath.Join(cwd, f)
			}
			if info, statErr := os.Stat(abs); statErr == nil && info.IsDir() {
				return 0, fmt.Errorf("confirm: %s is a directory; name a file as FILE:LINE", f)
			}
		}
		if w, err = load(o, cwd, files); err != nil {
			return 0, err
		}
		ctx := w.ctx
		for _, f := range files {
			refs, err := modus.DiscoverDocs([]string{f}, cwd, ctx.Root)
			if err != nil {
				return 0, err
			}
			if len(refs) != 1 {
				return 0, fmt.Errorf("confirm: %s is not a file", f)
			}
			rel := refs[0].Rel
			if _, ok := w.abs[rel]; !ok {
				return 0, fmt.Errorf("confirm: %s does not start with <!-- modus %s -->", f, modus.Version)
			}
			if _, seen := targets[rel]; !seen {
				order = append(order, rel)
			}
			targets[rel] = append(targets[rel], lines[f]...)
		}
	}

	if len(order) == 0 {
		fmt.Fprintln(out, "nothing to confirm")
		return exitOK, nil
	}
	byFile := map[string]*modus.Document{}
	for _, d := range w.docs {
		byFile[d.File] = d
	}
	// Work out every result before writing anything: when one target is
	// refused, no document is changed. SPEC.md section 7.5.
	type result struct {
		rel  string
		src  []byte
		done []modus.Confirmation
	}
	var results []result
	for _, rel := range order {
		src, done, err := w.ctx.Confirm(byFile[rel], targets[rel], o.missing)
		if err != nil {
			return 0, err
		}
		results = append(results, result{rel, src, done})
	}
	for _, r := range results {
		changed := false
		for _, c := range r.done {
			changed = changed || c.Changed
		}
		if changed {
			path := w.abs[r.rel]
			mode := os.FileMode(0o644)
			if info, err := os.Stat(path); err == nil {
				mode = info.Mode().Perm()
			}
			if err := os.WriteFile(path, r.src, mode); err != nil {
				return 0, err
			}
			w.ctx.Forget(r.rel)
		}
		for _, c := range r.done {
			var parts []string
			if c.Pin != "" {
				parts = append(parts, "pin "+c.Pin)
			}
			if c.AsOf != "" {
				parts = append(parts, "as_of "+c.AsOf)
			}
			note := ""
			if !c.Changed {
				note = " (already up to date)"
			}
			fmt.Fprintf(out, "confirmed %s:%d  %s%s\n", c.File, c.Line, strings.Join(parts, ", "), note)
		}
	}
	return exitOK, nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ---- export ----

func cmdExport(o *options, cwd string, out io.Writer) (int, error) {
	if o.format != "" && o.format != "json" {
		return 0, fmt.Errorf("export: unknown format %q (json)", o.format)
	}
	w, err := load(o, cwd, o.args)
	if err != nil {
		return 0, err
	}
	docs := []string{}
	for _, d := range w.docs {
		docs = append(docs, d.File)
	}
	stmts := w.statements
	if stmts == nil {
		stmts = []*modus.Statement{}
	}
	diags := w.diags
	if diags == nil {
		diags = []modus.Diagnostic{}
	}
	return exitOK, writeJSON(out, map[string]any{
		"modus":       modus.Version,
		"today":       w.ctx.Today.Format("2006-01-02"),
		"documents":   docs,
		"statements":  stmts,
		"diagnostics": diags,
	})
}

// safeWriter escapes control characters on the way out. Line feed and tab
// pass through; everything else that a terminal or a Markdown renderer could
// act on is written as \xNN or \uNNNN.
type safeWriter struct{ w io.Writer }

func (s safeWriter) Write(p []byte) (int, error) {
	if _, err := io.WriteString(s.w, escapeControl(string(p))); err != nil {
		return 0, err
	}
	return len(p), nil
}

func escapeControl(s string) string {
	clean := true
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < 0x20 && c != '\n' && c != '\t') || c >= 0x7f {
			clean = false
			break
		}
	}
	if clean {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case r < 0x20 || (r >= 0x7f && r <= 0x9f):
			fmt.Fprintf(&b, `\x%02x`, r)
		case r == 0x200e || r == 0x200f || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069):
			fmt.Fprintf(&b, `\u%04x`, r) // direction marks and overrides
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

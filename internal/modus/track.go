package modus

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Context holds what tracking needs besides the documents: the root
// directory and the evaluation date.
type Context struct {
	Root  string
	Today time.Time
	Mode  string // "git" or "walk"; set once files have been listed

	files  []string
	loaded bool
	hashes map[string]string
	self   map[string]string // document path as given -> its entry in files
}

// NewContext returns a Context for root, evaluated on the given date.
func NewContext(root string, today time.Time) *Context {
	return &Context{Root: root, Today: today, hashes: map[string]string{}, self: map[string]string{}}
}

// Files returns the files watch patterns are matched against.
func (c *Context) Files() ([]string, error) {
	if !c.loaded {
		files, mode, err := ListFiles(c.Root)
		if err != nil {
			return nil, err
		}
		c.files, c.Mode, c.loaded = files, mode, true
	}
	return c.files, nil
}

// watched returns the files matched by the statement's watch field and the
// patterns that matched nothing. The document that holds the statement is
// never part of its own watch set.
func (c *Context) watched(st *Statement) (matched []string, empty []string, err error) {
	files, err := c.Files()
	if err != nil {
		return nil, nil, err
	}
	self := c.selfIn(files, st.File)
	hit := map[string]bool{}
	for _, raw := range splitPatterns(st.Fields["watch"]) {
		p, perr := NormalizePattern(raw)
		if perr != nil {
			continue
		}
		var re *regexp.Regexp
		if re, perr = CompileGlob(p); perr != nil {
			continue
		}
		n := 0
		for _, f := range files {
			if f != self && re.MatchString(f) {
				n++
				hit[f] = true
			}
		}
		if n == 0 {
			empty = append(empty, raw)
		}
	}
	for _, f := range files { // files is sorted, so matched is sorted
		if hit[f] {
			matched = append(matched, f)
		}
	}
	return matched, empty, nil
}

// selfIn returns the entry of files that is the document doc. The file set
// may spell the path differently from the command line (letter case on a
// case-insensitive file system), so entries that differ only in case are
// compared by file identity. SPEC.md section 7.2.
func (c *Context) selfIn(files []string, doc string) string {
	if s, ok := c.self[doc]; ok {
		return s
	}
	self := doc
	var docInfo os.FileInfo
	for _, f := range files {
		if f == doc {
			self = f
			break
		}
		if !strings.EqualFold(f, doc) {
			continue
		}
		if docInfo == nil {
			info, err := os.Stat(filepath.Join(c.Root, filepath.FromSlash(doc)))
			if err != nil {
				break
			}
			docInfo = info
		}
		if info, err := os.Stat(filepath.Join(c.Root, filepath.FromSlash(f))); err == nil && os.SameFile(docInfo, info) {
			self = f
			break
		}
	}
	c.self[doc] = self
	return self
}

// Digest computes the content digest of a sorted file list, SPEC.md
// section 7.3: the SHA-256 of a manifest with one line per file,
// "<sha256 of the file's bytes, hex><two spaces><path>\n".
func (c *Context) Digest(files []string) (string, error) {
	var manifest strings.Builder
	for _, f := range files {
		h, ok := c.hashes[f]
		if !ok {
			data, err := os.ReadFile(filepath.Join(c.Root, filepath.FromSlash(f)))
			if err != nil {
				return "", err
			}
			sum := sha256.Sum256(data)
			h = hex.EncodeToString(sum[:])
			c.hashes[f] = h
		}
		manifest.WriteString(h)
		manifest.WriteString("  ")
		manifest.WriteString(f)
		manifest.WriteString("\n")
	}
	sum := sha256.Sum256([]byte(manifest.String()))
	return hex.EncodeToString(sum[:]), nil
}

// Evaluate computes st.Tracking and returns the diagnostics that depend on
// the file system (W004, W005).
func (c *Context) Evaluate(st *Statement) ([]Diagnostic, error) {
	t := &Tracking{}
	st.Tracking = t
	var diags []Diagnostic
	warn := func(field, code, msg string) {
		line := st.Line
		if p, ok := st.pos[field]; ok {
			line = p.start
		}
		diags = append(diags, Diagnostic{File: st.File, Line: line, Code: code, Severity: SevWarning, Message: msg})
	}
	add := func(state string) {
		if !t.Has(state) {
			t.States = append(t.States, state)
		}
	}
	unknown := func(reason string) {
		add(StateIndeterminate)
		if t.Reason != "" {
			t.Reason += "; "
		}
		t.Reason += reason
	}

	_, hasWatch := st.Fields["watch"]
	_, hasRecheck := st.Fields["recheck"]

	if hasWatch {
		t.Pin = st.Fields["pin"]
		if st.invalid["watch"] || st.invalid["pin"] {
			unknown("watch or pin has errors; run: modus validate")
		} else {
			files, empty, err := c.watched(st)
			if err != nil {
				return nil, err
			}
			for _, p := range empty {
				warn("watch", "W004", "watch pattern \""+p+"\" matches no files")
			}
			t.Matched = len(files)
			switch {
			case len(files) == 0:
				unknown("watch matches no files")
			default:
				digest, err := c.Digest(files)
				if err != nil {
					return nil, err
				}
				t.Digest = digest
				switch {
				case t.Pin == "":
					unknown("no pin recorded; run: modus confirm " + st.File + ":" + strconv.Itoa(st.Line))
					warn("watch", "W005", "watch without pin; run: modus confirm "+st.File+":"+strconv.Itoa(st.Line))
				case strings.HasPrefix(digest, t.Pin):
					add(StateUnchanged)
				default:
					add(StateChanged)
				}
			}
		}
	}

	if hasRecheck {
		if st.invalid["recheck"] || st.invalid["as_of"] {
			unknown("recheck or as_of has errors; run: modus validate")
		} else {
			asOf, _ := time.Parse(dateLayout, st.Fields["as_of"])
			if due, ok := recheckDue(asOf, st.Fields["recheck"]); ok {
				t.Due = due.Format(dateLayout)
				if c.Today.Before(due) {
					add(StateScheduled)
				} else {
					add(StateOverdue)
				}
			} else {
				unknown("recheck or as_of has errors; run: modus validate")
			}
		}
	}

	if !hasWatch && !hasRecheck {
		add(StateUntracked)
	}
	return diags, nil
}

// Forget drops what is cached about one file, after it has been rewritten.
func (c *Context) Forget(file string) {
	delete(c.hashes, file)
}

// Watches reports whether one of the statement's watch patterns matches the
// root-relative path. It asks about the pattern only: the file need not
// exist. The document that holds the statement never matches.
// SPEC.md section 9, "query --watching".
func (st *Statement) Watches(path string) bool {
	watch, ok := st.Fields["watch"]
	if !ok || path == st.File {
		return false
	}
	for _, raw := range splitPatterns(watch) {
		p, err := NormalizePattern(raw)
		if err != nil {
			continue
		}
		re, err := CompileGlob(p)
		if err != nil {
			continue
		}
		if re.MatchString(path) {
			return true
		}
	}
	return false
}

package modus

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Confirmation describes what "modus confirm" did for one statement. Line is
// where the statement starts in the returned source.
type Confirmation struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Pin     string `json:"pin,omitempty"`
	AsOf    string `json:"as_of,omitempty"`
	Changed bool   `json:"changed"`
}

// PinLength is the number of hex digits "modus confirm" writes.
const PinLength = 12

var reBullet = `^(\s*(?:[-*+]|[0-9]{1,9}[.)])[ \t]+)`

// Confirm records a review of the statements that start at the given lines
// of doc. For a statement with watch it writes the current content digest to
// pin. For a statement with recheck it sets as_of to the evaluation date,
// unless pinOnly is set. It returns the new source text.
//
// Confirm does not verify anything. It records that someone declared the
// statement reviewed against the present state.
func (c *Context) Confirm(doc *Document, lines []int, pinOnly bool) ([]byte, []Confirmation, error) {
	type edit struct {
		line   int // 1-based source line
		insert bool
		text   string // replacement line, or line to insert after
	}
	var edits []edit
	var done []Confirmation

	byLine := map[int]*Statement{}
	for _, st := range doc.Statements {
		byLine[st.Line] = st
	}

	raw := append([]string(nil), doc.rawLines...)
	// ending returns the line terminator used at the given line. A last line
	// without a terminator takes the one of the line before it.
	ending := func(line int) string {
		for i := line - 1; i >= 0; i-- {
			switch {
			case strings.HasSuffix(raw[i], "\r\n"):
				return "\r\n"
			case strings.HasSuffix(raw[i], "\n"):
				return "\n"
			}
		}
		return "\n"
	}

	setField := func(st *Statement, key, value string) error {
		p := st.pos[key]
		if p.start != p.end {
			return fmt.Errorf("%s:%d: field %s spans several lines; put it on one line", doc.File, p.start, key)
		}
		re := regexp.MustCompile(reBullet + regexp.QuoteMeta(key) + `:`)
		src := raw[p.start-1]
		loc := re.FindStringIndex(src)
		if loc == nil {
			return fmt.Errorf("%s:%d: cannot rewrite field %s", doc.File, p.start, key)
		}
		// The parsed value excludes its surrounding whitespace. Locate that
		// exact value in the original line and preserve every other byte.
		old := st.Fields[key]
		start := strings.Index(src[loc[1]:], old)
		if start == -1 {
			return fmt.Errorf("%s:%d: cannot locate field %s value", doc.File, p.start, key)
		}
		start += loc[1]
		edits = append(edits, edit{line: p.start, text: src[:start] + value + src[start+len(old):]})
		return nil
	}

	seen := map[int]bool{}
	for _, ln := range lines {
		if seen[ln] {
			continue // the same statement named twice
		}
		seen[ln] = true
		st := byLine[ln]
		if st == nil {
			return nil, nil, fmt.Errorf("%s:%d: no statement starts on this line", doc.File, ln)
		}
		if len(st.invalid) > 0 {
			return nil, nil, fmt.Errorf("%s:%d: fix the errors reported by \"modus validate\" first", doc.File, ln)
		}
		_, hasWatch := st.Fields["watch"]
		_, hasRecheck := st.Fields["recheck"]
		if !hasWatch && (!hasRecheck || pinOnly) {
			return nil, nil, fmt.Errorf("%s:%d: nothing to confirm: the statement is not tracked", doc.File, ln)
		}
		conf := Confirmation{File: doc.File, Line: ln}

		if hasWatch {
			files, _, err := c.watched(st)
			if err != nil {
				return nil, nil, err
			}
			if len(files) == 0 {
				return nil, nil, fmt.Errorf("%s:%d: watch matches no files; there is nothing to pin", doc.File, ln)
			}
			digest, err := c.Digest(files)
			if err != nil {
				return nil, nil, err
			}
			conf.Pin = digest[:PinLength]
			old, hasPin := st.Fields["pin"]
			switch {
			case hasPin && strings.HasPrefix(digest, old):
				conf.Pin = old
			case hasPin:
				if err := setField(st, "pin", conf.Pin); err != nil {
					return nil, nil, err
				}
				conf.Changed = true
			default:
				wp := st.pos["watch"]
				m := regexp.MustCompile(reBullet + `watch:`).FindStringSubmatch(raw[wp.start-1])
				if m == nil {
					return nil, nil, fmt.Errorf("%s:%d: cannot find the watch field to add pin after", doc.File, wp.start)
				}
				edits = append(edits, edit{line: wp.end, insert: true, text: m[1] + "pin: " + conf.Pin})
				conf.Changed = true
			}
		}

		if hasRecheck && !pinOnly {
			today := c.Today.Format(dateLayout)
			if _, ok := recheckDue(c.Today, st.Fields["recheck"]); !ok {
				return nil, nil, fmt.Errorf("%s:%d: cannot set as_of to %s: recheck would yield a due date after 9999-12-31", doc.File, ln, today)
			}
			conf.AsOf = today
			if st.Fields["as_of"] != today {
				if err := setField(st, "as_of", today); err != nil {
					return nil, nil, err
				}
				conf.Changed = true
			}
		}
		done = append(done, conf)
	}

	// Report lines of the new source: each pin inserted above a statement
	// moves it down by one.
	for i := range done {
		ln := done[i].Line
		for _, e := range edits {
			if e.insert && e.line < ln {
				done[i].Line++
			}
		}
	}

	// Apply from the bottom up so earlier line numbers stay valid.
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].line > edits[j].line })
	for _, e := range edits {
		if !e.insert {
			raw[e.line-1] = e.text
			continue
		}
		eol := ending(e.line)
		if !strings.HasSuffix(raw[e.line-1], "\n") {
			// The watch was the last, unterminated line. Separate the new
			// item from it, but keep the document's end unterminated.
			raw[e.line-1] += eol
			eol = ""
		}
		rest := append([]string{e.text + eol}, raw[e.line:]...)
		raw = append(raw[:e.line], rest...)
	}
	return []byte(strings.Join(raw, "")), done, nil
}

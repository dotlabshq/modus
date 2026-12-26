package modus

import (
	"regexp"
	"strings"
)

// The scanner is line oriented on purpose: SPEC.md section 4 defines statement
// recognition in terms of lines, so that it can be reimplemented in any
// language without a full Markdown parser.

var (
	reOptIn     = regexp.MustCompile(`^<!--[ \t]*modus[ \t]+([0-9]+\.[0-9]+)[ \t]*-->$`)
	reItem      = regexp.MustCompile(`^([-*+]|[0-9]{1,9}[.)])([ \t]+)(.*)$`)
	reItemEmpty = regexp.MustCompile(`^([-*+]|[0-9]{1,9}[.)])$`)
	reAnno      = regexp.MustCompile(`^@([A-Za-z][A-Za-z0-9_-]*)(:?)(?:[ \t]+(.*))?$`)
	reAnnoColon = regexp.MustCompile(`^@([A-Za-z][A-Za-z0-9_-]*)(:)(.*)$`)
	reField     = regexp.MustCompile(`^([A-Za-z_]+):(?:[ \t]+(.*))?$`)
	reFence     = regexp.MustCompile("^(`{3,}|~{3,})(.*)$")
	reHeading   = regexp.MustCompile(`^#{1,6}([ \t]|$)`)
	reThematic  = regexp.MustCompile(`^(?:\*[ \t]*){3,}$|^(?:-[ \t]*){3,}$|^(?:_[ \t]*){3,}$`)
)

// Parse reads one Markdown document. A document without the opt-in line is
// returned with OptedIn false and no statements.
func Parse(file string, src []byte) *Document {
	doc := &Document{File: file}
	doc.rawLines = strings.SplitAfter(string(src), "\n")
	n := len(doc.rawLines)
	if n > 0 && doc.rawLines[n-1] == "" {
		n--
	}
	text := make([]string, n)
	for i := 0; i < n; i++ {
		text[i] = strings.TrimRight(doc.rawLines[i], "\r\n")
	}
	if n > 0 {
		text[0] = strings.TrimPrefix(text[0], "\xef\xbb\xbf")
	}

	// Optional YAML front matter may precede the opt-in line.
	start := 0
	if n > 0 && text[0] == "---" {
		for j := 1; j < n; j++ {
			if text[j] == "---" || text[j] == "..." {
				start = j + 1
				break
			}
		}
	}
	i := start
	for i < n && strings.TrimSpace(text[i]) == "" {
		i++
	}
	if i >= n {
		return doc
	}
	m := reOptIn.FindStringSubmatch(strings.TrimSpace(text[i]))
	if m == nil {
		return doc
	}
	doc.OptedIn = true
	doc.Version = m[1]
	if doc.Version != Version {
		doc.diag(i+1, "E011", SevError, "unsupported Modus version "+doc.Version+" (this tool reads "+Version+")")
		return doc
	}

	sc := &scanner{doc: doc}
	for j := i + 1; j < n; j++ {
		sc.line(j+1, text[j])
	}
	sc.finish()
	doc.sortDiagnostics()
	return doc
}

type item struct {
	contentCol int
	stmt       *Statement // set when this list item is a statement
	inStmt     bool       // true for any item nested below a statement
}

// para is the paragraph that continuation lines currently extend.
type para struct {
	stmt  *Statement // nil: the paragraph is not captured
	field string     // "" means the statement text
}

type scanner struct {
	doc       *Document
	stack     []*item
	para      *para
	blank     bool
	inFence   bool
	fenceChar byte
	fenceLen  int
	inComment bool
}

func (s *scanner) line(ln int, raw string) {
	if s.inFence {
		if isClosingFence(strings.TrimSpace(raw), s.fenceChar, s.fenceLen) {
			s.inFence = false
		}
		return
	}
	if s.inComment {
		if strings.Contains(raw, "-->") {
			s.inComment = false
		}
		return
	}
	exp := expandLeadingTabs(raw)
	trim := strings.TrimLeft(exp, " ")
	indent := len(exp) - len(trim)
	trim = strings.TrimRight(trim, " \t")
	if trim == "" {
		s.blank = true
		return
	}

	if strings.HasPrefix(trim, "<!--") {
		s.blockStart(indent)
		if !strings.Contains(trim[4:], "-->") {
			s.inComment = true
		}
		return
	}
	if m := reFence.FindStringSubmatch(trim); m != nil {
		ch := m[1][0]
		if ch != '`' || !strings.Contains(m[2], "`") {
			s.blockStart(indent)
			s.inFence, s.fenceChar, s.fenceLen = true, ch, len(m[1])
			return
		}
	}
	if strings.HasPrefix(trim, ">") {
		s.blockStart(indent)
		return
	}
	if reHeading.MatchString(trim) || reThematic.MatchString(trim) {
		s.blockStart(indent)
		return
	}
	if m := reItem.FindStringSubmatch(trim); m != nil {
		if s.item(ln, indent, m[1], m[2], m[3]) {
			return
		}
	} else if m := reItemEmpty.FindStringSubmatch(trim); m != nil {
		if s.item(ln, indent, m[1], " ", "") {
			return
		}
	}
	s.text(ln, indent, trim)
}

// blockStart handles a line that begins a non-paragraph block. It ends the
// open paragraph and closes list items the line is not indented into.
func (s *scanner) blockStart(indent int) {
	s.para = nil
	s.blank = false
	s.popTo(indent)
}

func (s *scanner) popTo(indent int) {
	for len(s.stack) > 0 && s.stack[len(s.stack)-1].contentCol > indent {
		s.stack = s.stack[:len(s.stack)-1]
	}
}

// item handles a list item line. It returns false when the line is indented
// four or more columns past its container, in which case it is not a list
// item (it is paragraph continuation or indented code).
func (s *scanner) item(ln, indent int, marker, sp, content string) bool {
	k := len(s.stack)
	for k > 0 && s.stack[k-1].contentCol > indent {
		k--
	}
	base := 0
	if k > 0 {
		base = s.stack[k-1].contentCol
	}
	if indent-base >= 4 {
		return false
	}
	s.stack = s.stack[:k]

	nsp := len(sp)
	if nsp > 4 {
		nsp = 1
	}
	it := &item{contentCol: indent + len(marker) + nsp}
	var parent *item
	if k > 0 {
		parent = s.stack[k-1]
	}
	s.para = &para{}
	s.blank = false
	s.itemLineBlock(ln, content)
	switch {
	case parent != nil && parent.stmt != nil:
		it.inStmt = true
		s.subItem(ln, parent.stmt, content)
	case parent != nil && parent.inStmt:
		it.inStmt = true
	default:
		s.annotation(ln, it, content)
	}
	s.stack = append(s.stack, it)
	return true
}

// itemLineBlock warns about a code fence or an HTML comment that starts on
// the list marker line. Section 4.1 recognises those only at the start of a
// line, so the region is not skipped; the line that was meant to close it is
// then read as an opener, and statements after it can be lost.
func (s *scanner) itemLineBlock(ln int, content string) {
	if m := reFence.FindStringSubmatch(content); m != nil {
		if m[1][0] != '`' || !strings.Contains(m[2], "`") {
			s.doc.diag(ln, "W007", SevWarning, "a code fence on a list marker line is not recognised; start it on its own line, or statements after it may be skipped")
		}
		return
	}
	if strings.HasPrefix(content, "<!--") && !strings.Contains(content[4:], "-->") {
		s.doc.diag(ln, "W007", SevWarning, "an HTML comment opened on a list marker line is not recognised; start it on its own line, or its content is read as ordinary text")
	}
}

// annotation inspects the content of a list item that is not below a statement.
func (s *scanner) annotation(ln int, it *item, content string) {
	m := reAnno.FindStringSubmatch(content)
	if m == nil {
		// A known type followed by a colon is malformed even when there is
		// no whitespace before the text. Other colon-prefixed text stays plain.
		m = reAnnoColon.FindStringSubmatch(content)
		if m == nil || !isType(strings.ToLower(m[1])) {
			return
		}
	}
	name, colon, rest := m[1], m[2], m[3]
	switch {
	case colon == "" && isType(name):
		st := &Statement{
			File:    s.doc.File,
			Line:    ln,
			Type:    name,
			Fields:  map[string]string{},
			pos:     map[string]fieldPos{},
			invalid: map[string]bool{},
		}
		if rest != "" {
			st.textParts = append(st.textParts, rest)
		}
		it.stmt = st
		s.para = &para{stmt: st}
		s.doc.Statements = append(s.doc.Statements, st)
	case isType(strings.ToLower(name)):
		s.doc.diag(ln, "E001", SevError, "malformed annotation @"+name+colon+": write @"+strings.ToLower(name)+" (lower case, no colon)")
	default:
		s.doc.diag(ln, "W002", SevWarning, "unknown annotation @"+name+" is not a Modus type")
	}
}

// subItem inspects a list item directly below a statement.
func (s *scanner) subItem(ln int, st *Statement, content string) {
	if m := reField.FindStringSubmatch(content); m != nil {
		key := m[1]
		if isField(key) {
			if _, dup := st.Fields[key]; dup {
				s.doc.diag(ln, "E003", SevError, "duplicate field "+key)
				return
			}
			st.Fields[key] = strings.TrimSpace(m[2])
			st.pos[key] = fieldPos{ln, ln}
			s.para = &para{stmt: st, field: key}
			return
		}
		if isField(strings.ToLower(key)) {
			s.doc.diag(ln, "W003", SevWarning, "\""+key+":\" looks like the field "+strings.ToLower(key)+" but field names are lower case; treated as plain text")
		}
		return
	}
	if m := reAnno.FindStringSubmatch(content); m != nil && isType(strings.ToLower(m[1])) {
		s.doc.diag(ln, "W006", SevWarning, "annotation below a statement is ignored; statements do not nest")
	}
}

// text handles a line that is neither blank, nor a block start, nor a list item.
func (s *scanner) text(ln, indent int, trim string) {
	if s.para != nil && !s.blank {
		if p := s.para; p.stmt != nil {
			if p.field == "" {
				p.stmt.textParts = append(p.stmt.textParts, trim)
			} else {
				v := p.stmt.Fields[p.field]
				if v == "" {
					v = trim
				} else {
					v += " " + trim
				}
				p.stmt.Fields[p.field] = v
				fp := p.stmt.pos[p.field]
				fp.end = ln
				p.stmt.pos[p.field] = fp
			}
		}
		return
	}
	s.popTo(indent)
	s.para = &para{}
	s.blank = false
}

func (s *scanner) finish() {
	kept := s.doc.Statements[:0]
	for _, st := range s.doc.Statements {
		st.Text = strings.Join(st.textParts, " ")
		if st.Text == "" {
			s.doc.diag(st.Line, "E002", SevError, "@"+st.Type+" has no text")
			continue
		}
		kept = append(kept, st)
		s.doc.validate(st)
	}
	s.doc.Statements = kept
}

func isClosingFence(t string, ch byte, min int) bool {
	if len(t) < min {
		return false
	}
	for i := 0; i < len(t); i++ {
		if t[i] != ch {
			return false
		}
	}
	return true
}

// expandLeadingTabs replaces leading tabs with spaces up to the next tab stop
// of four, so that indentation can be measured in columns.
func expandLeadingTabs(line string) string {
	col := 0
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case ' ':
			col++
		case '\t':
			col += 4 - col%4
		default:
			return strings.Repeat(" ", col) + line[i:]
		}
	}
	return ""
}

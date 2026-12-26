package modus

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

// NormalizePattern cleans one watch pattern and rejects the forms SPEC.md
// section 7.1 forbids. Patterns are relative to the root and use "/".
func NormalizePattern(p string) (string, error) {
	p = strings.TrimSpace(p)
	if len(p) >= 2 && strings.HasPrefix(p, "`") && strings.HasSuffix(p, "`") {
		p = strings.TrimSpace(p[1 : len(p)-1])
	}
	p = strings.TrimPrefix(p, "./")
	switch {
	case p == "":
		return "", errors.New("empty pattern")
	case strings.HasPrefix(p, "/"):
		return "", errors.New("patterns are relative to the root and must not start with /")
	case strings.Contains(p, "\\"):
		return "", errors.New("use / as the path separator")
	case strings.Contains(p, "`"):
		return "", errors.New("unbalanced backtick")
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return "", errors.New("patterns must not contain ..")
		}
	}
	if strings.HasSuffix(p, "/") {
		p += "**"
	}
	return p, nil
}

// CompileGlob turns a normalized pattern into a regular expression.
//
//   - any run of characters within one path segment
//     ?   one character within a path segment
//     **  any run of characters, across segments
//     **/ at the start of a segment: zero or more whole directories
//
// Every other character is literal. There are no character classes.
func CompileGlob(p string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(p); {
		switch {
		case strings.HasPrefix(p[i:], "**/") && (i == 0 || p[i-1] == '/'):
			b.WriteString("(?:[^/]+/)*")
			i += 3
		case strings.HasPrefix(p[i:], "**"):
			b.WriteString(".*")
			i += 2
		case p[i] == '*':
			b.WriteString("[^/]*")
			i++
		case p[i] == '?':
			b.WriteString("[^/]")
			i++
		default:
			r, size := utf8.DecodeRuneInString(p[i:])
			b.WriteString(regexp.QuoteMeta(string(r)))
			i += size
		}
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}

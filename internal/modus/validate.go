package modus

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	reRecheck = regexp.MustCompile(`^[1-9][0-9]*d$`)
	rePin     = regexp.MustCompile(`^[0-9a-f]{12,64}$`)
)

const dateLayout = "2006-01-02"

// validate runs the checks that need only the document itself. Checks that
// need the file system (W004, W005) are made by Context.Evaluate.
func (d *Document) validate(st *Statement) {
	line := func(field string) int {
		if p, ok := st.pos[field]; ok {
			return p.start
		}
		return st.Line
	}
	bad := func(field, code, msg string) {
		st.invalid[field] = true
		d.diag(line(field), code, SevError, msg)
	}

	for _, f := range Fields {
		if v, ok := st.Fields[f]; ok && v == "" {
			bad(f, "E004", "field "+f+" has no value")
		}
	}

	if v, ok := st.Fields["as_of"]; ok && v != "" {
		if _, err := time.Parse(dateLayout, v); err != nil {
			bad("as_of", "E005", "as_of must be a date written YYYY-MM-DD, got \""+v+"\"")
		}
	}

	if v, ok := st.Fields["recheck"]; ok && v != "" {
		if !reRecheck.MatchString(v) {
			bad("recheck", "E006", "recheck must be a whole number of days such as 30d, got \""+v+"\"")
		} else if _, has := st.Fields["as_of"]; !has {
			bad("recheck", "E007", "recheck needs as_of: the interval has no start date")
		} else if !st.invalid["as_of"] {
			asOf, _ := time.Parse(dateLayout, st.Fields["as_of"])
			if _, ok := recheckDue(asOf, v); !ok {
				bad("recheck", "E006", "recheck must yield a due date no later than 9999-12-31")
			}
		}
	}

	if v, ok := st.Fields["watch"]; ok && v != "" {
		for _, p := range splitPatterns(v) {
			if _, err := NormalizePattern(p); err != nil {
				bad("watch", "E010", "invalid watch pattern \""+p+"\": "+err.Error())
			}
		}
	}

	if v, ok := st.Fields["pin"]; ok && v != "" {
		if !rePin.MatchString(v) {
			bad("pin", "E008", "pin must be 12 to 64 lower-case hex digits; it is written by \"modus confirm\"")
		} else if _, has := st.Fields["watch"]; !has {
			bad("pin", "E009", "pin without watch: there is nothing to pin")
		}
	}

	if st.Type == "fact" {
		_, hasSource := st.Fields["source"]
		_, hasCheck := st.Fields["check"]
		if !hasSource && !hasCheck {
			d.diag(st.Line, "W001", SevWarning, "unsupported fact: no source and no check")
		}
	}
}

// recheckDue calculates a due date only when it fits the four-digit year
// format. Both operands are UTC calendar dates. Compare whole days using
// Unix seconds: time.Duration cannot represent the full calendar range.
func recheckDue(asOf time.Time, v string) (time.Time, bool) {
	days, err := strconv.ParseInt(strings.TrimSuffix(v, "d"), 10, 64)
	last := time.Date(9999, time.December, 31, 0, 0, 0, 0, time.UTC)
	remaining := (last.Unix() - asOf.Unix()) / 86400
	if err != nil || days <= 0 || days > remaining {
		return time.Time{}, false
	}
	return asOf.AddDate(0, 0, int(days)), true
}

// splitPatterns splits a watch value on commas.
func splitPatterns(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

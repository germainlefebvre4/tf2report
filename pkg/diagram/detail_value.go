package diagram

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxValueRunes is the length of the content of a displayed value (research R-005).
const maxValueRunes = 40

// Units of the summary of a composite value.
const (
	unitItem = "item"
	unitKey  = "key"
)

// displayValue writes a decoded JSON value as one short line: strings are
// quoted, cut at maxValueRunes and stripped of control characters; lists and
// maps are summarized, never expanded.
func displayValue(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		return quoteShort(t)
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case []interface{}:
		return plural(len(t), unitItem)
	case map[string]interface{}:
		return plural(len(t), unitKey)
	default:
		return "value"
	}
}

func plural(n int, unit string) string {
	prefix, suffix := "[", "]"
	if unit == unitKey {
		prefix, suffix = "{", "}"
	}
	s := strconv.Itoa(n) + " " + unit
	if n != 1 {
		s += "s"
	}
	return prefix + s + suffix
}

// quoteShort replaces control characters by a space, cuts to maxValueRunes of
// content (a single ellipsis marks the cut) and quotes the result.
func quoteShort(s string) string {
	var b strings.Builder
	n := 0
	cut := false
	for _, r := range s {
		if n == maxValueRunes {
			cut = true
			break
		}
		if unicode.IsControl(r) || r == utf8.RuneError {
			r = ' '
		}
		b.WriteRune(r)
		n++
	}
	out := b.String()
	if cut {
		out += "…"
	}
	return `"` + out + `"`
}

package diagram

import (
	"strings"
	"unicode"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// Tokens that the rules of research R-004 name.
const (
	keyToken    = "key"
	secretToken = "secret"
)

// strongTokens are whole tokens that make a path segment secret-looking.
var strongTokens = map[string]bool{
	"password": true, "passwd": true, "passphrase": true, "pwd": true, secretToken: true,
	"token": true, "credential": true, "credentials": true, "authorization": true, "bearer": true,
}

// classOf returns the sensitivity class of a path. The plan marks win the label:
// a path both marked and secret-looking is sensitive. The trees are the decoded
// before_sensitive and after_sensitive values, in any JSON shape.
func classOf(before, after any, path []terraform.PathStep) Class {
	if marked(before, path) || marked(after, path) {
		return ClassSensitive
	}
	if maskedName(path) {
		return ClassMasked
	}
	return ClassPlain
}

// marked tells whether a sensitivity tree has true at the path, at an ancestor
// or anywhere below it. A bare true at any level marks everything below it.
func marked(tree any, path []terraform.PathStep) bool {
	for _, step := range path {
		if b, ok := tree.(bool); ok {
			return b
		}
		next, ok := child(tree, step)
		if !ok {
			return false
		}
		tree = next
	}
	return containsTrue(tree)
}

// child returns the child of a decoded JSON value for one path step.
func child(tree any, step terraform.PathStep) (any, bool) {
	switch t := tree.(type) {
	case map[string]interface{}:
		if step.IsIndex {
			return nil, false
		}
		v, ok := t[step.Key]
		return v, ok
	case []interface{}:
		if !step.IsIndex || step.Index < 0 || step.Index >= len(t) {
			return nil, false
		}
		return t[step.Index], true
	default:
		return nil, false
	}
}

// containsTrue tells whether a decoded JSON value is true or holds a true.
func containsTrue(tree any) bool {
	switch t := tree.(type) {
	case bool:
		return t
	case map[string]interface{}:
		for _, v := range t {
			if containsTrue(v) {
				return true
			}
		}
	case []interface{}:
		for _, v := range t {
			if containsTrue(v) {
				return true
			}
		}
	}
	return false
}

// maskedName tells whether any key of the path looks like a secret name.
func maskedName(path []terraform.PathStep) bool {
	for _, step := range path {
		if !step.IsIndex && secretLooking(step.Key) {
			return true
		}
	}
	return false
}

// secretLooking applies the whole-token rules of research R-004 to one name.
func secretLooking(name string) bool {
	tokens := tokenize(name)
	for i, tok := range tokens {
		if strongTokens[tok] || strongTokens[strings.TrimSuffix(tok, "s")] {
			return true
		}
		if tok == "connection" && i+1 < len(tokens) && tokens[i+1] == "string" {
			return true
		}
	}
	n := len(tokens)
	return n >= 2 && tokens[n-1] == keyToken && tokens[n-2] != "public"
}

// tokenize splits a name into lower-case tokens at underscores, hyphens,
// spaces, dots and camelCase boundaries.
func tokenize(name string) []string {
	var tokens []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			tokens = append(tokens, strings.ToLower(string(cur)))
			cur = cur[:0]
		}
	}
	runes := []rune(name)
	for i, r := range runes {
		if r == '_' || r == '-' || r == '.' || unicode.IsSpace(r) {
			flush()
			continue
		}
		if unicode.IsUpper(r) && len(cur) > 0 {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return tokens
}

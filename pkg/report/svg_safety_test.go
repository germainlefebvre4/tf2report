package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// attributeValues collects every string found under before, after, before_sensitive,
// after_sensitive and after_unknown of every resource change of a fixture.
func attributeValues(t *testing.T, name string) []string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "plans", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var doc struct {
		ResourceChanges []struct {
			Change map[string]any `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode fixture %s: %v", name, err)
	}
	var out []string
	for _, rc := range doc.ResourceChanges {
		for _, key := range []string{"before", "after", "before_sensitive", "after_sensitive", "after_unknown"} {
			collectStrings(rc.Change[key], &out)
		}
	}
	return out
}

func collectStrings(v any, out *[]string) {
	switch t := v.(type) {
	case string:
		*out = append(*out, t)
	case map[string]any:
		for _, child := range t {
			collectStrings(child, out)
		}
	case []any:
		for _, child := range t {
			collectStrings(child, out)
		}
	}
}

// TestSVG_NoValuesByDefault pins SC-004: without --show-values no attribute value appears in the image;
// attribute names may.
func TestSVG_NoValuesByDefault(t *testing.T) {
	for _, fixture := range []string{"terraform/sensitive.json", "diagram/aws-network.json", "diagram/change-details.json"} {
		t.Run(fixture, func(t *testing.T) {
			values := attributeValues(t, fixture)
			if len(values) == 0 {
				t.Fatalf("fixture %s has no attribute value to look for", fixture)
			}
			doc := renderSVG(t, loadRealPlan(t, fixture), SVGOptions{})
			for _, v := range values {
				if len(v) < 6 {
					continue // too short to be told apart from markup and labels
				}
				if strings.Contains(doc, v) {
					t.Errorf("output contains attribute value %q", v)
				}
			}
		})
	}
}

func TestSVG_Escaping(t *testing.T) {
	for _, name := range []string{"diagram/change-details.json"} {
		doc := renderSVG(t, loadRealPlan(t, name), SVGOptions{})
		assertWellFormed(t, doc)
		if strings.Contains(doc, "<b>") {
			t.Errorf("%s: output contains an unescaped tag", name)
		}
	}
	doc := renderSVG(t, hostilePlan(), SVGOptions{})

	assertWellFormed(t, doc)
	for _, raw := range []string{"a<b>", "<x>", "<i>", "aws_in<stance>", "\x07"} {
		if strings.Contains(doc, raw) {
			t.Errorf("output contains unescaped %q", raw)
		}
	}
	if !strings.Contains(doc, "&lt;") || !strings.Contains(doc, "&amp;") {
		t.Errorf("output does not escape markup characters")
	}
}

// withheldValues is the oracle of SC-003. It is written here, with its own tree walk and its own
// secret-name check, and does not call production code: it collects every string that sits under a
// true of before_sensitive/after_sensitive, or under a secret-looking name.
func withheldValues(t *testing.T, name string) []string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "plans", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var doc struct {
		ResourceChanges []struct {
			Change map[string]any `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode fixture %s: %v", name, err)
	}
	var out []string
	for _, rc := range doc.ResourceChanges {
		for _, side := range []string{"before", "after"} {
			marks := rc.Change[side+"_sensitive"]
			walkWithheld(rc.Change[side], marks, "", false, &out)
			walkWithheld(rc.Change[side], rc.Change[otherSide(side)+"_sensitive"], "", false, &out)
		}
	}
	return out
}

func otherSide(side string) string {
	if side == "before" {
		return "after"
	}
	return "before"
}

// oracleSecretName is a deliberately plain check, independent of the production tokenizer.
func oracleSecretName(key string) bool {
	k := strings.ToLower(key)
	for _, word := range []string{"password", "passwd", "passphrase", "secret", "token", "credential", "authorization",
		"bearer", "apikey", "api_key", "private_key", "access_key", "connection_string", "connectionstring"} {
		if strings.Contains(k, word) {
			return true
		}
	}
	return strings.HasSuffix(k, "_key") && !strings.HasPrefix(k, "public_")
}

func walkWithheld(value, marks any, key string, inherited bool, out *[]string) {
	withheld := inherited || oracleSecretName(key)
	if b, ok := marks.(bool); ok && b {
		withheld = true
	}
	switch v := value.(type) {
	case string:
		if withheld {
			*out = append(*out, v)
		}
	case map[string]any:
		m, _ := marks.(map[string]any)
		for k, child := range v {
			walkWithheld(child, m[k], k, withheld, out)
		}
	case []any:
		l, _ := marks.([]any)
		for i, child := range v {
			var childMarks any
			if i < len(l) {
				childMarks = l[i]
			}
			walkWithheld(child, childMarks, key, withheld, out)
		}
	}
}

// TestSVG_NeverWithheldValues pins SC-003: with every option, a value marked sensitive or under a
// secret-looking name never appears in the image.
func TestSVG_NeverWithheldValues(t *testing.T) {
	fixtures := []string{"terraform/sensitive.json", "terraform/provider-sensitive.json", "opentofu/sensitive.json",
		"diagram/change-details.json", "sensitive.json"}
	for _, fixture := range fixtures {
		values := withheldValues(t, fixture)
		for _, show := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/show=%v", fixture, show), func(t *testing.T) {
				plan := loadRealPlan(t, fixture)
				ids := identifiers(plan)
				doc := renderSVG(t, plan, SVGOptions{ShowValues: show})
				for _, v := range values {
					if len(v) >= 6 && !strings.Contains(ids, v) && strings.Contains(doc, v) {
						t.Errorf("image contains the withheld value %q", v)
					}
				}
			})
		}
	}
	if len(withheldValues(t, "diagram/change-details.json")) == 0 {
		t.Fatal("the oracle found no withheld value in change-details.json")
	}
}

func TestSVG_UnmarkedSecretAndPlainValues(t *testing.T) {
	plan := loadRealPlan(t, "diagram/change-details.json")
	shown := renderSVG(t, plan, SVGOptions{ShowValues: true})
	hidden := renderSVG(t, plan, SVGOptions{})
	for name, doc := range map[string]string{"shown": shown, "hidden": hidden} {
		if strings.Contains(doc, "SYNTHETIC-SECRET-UNMARKED") {
			t.Errorf("%s: the unmarked secret-looking value is in the image", name)
		}
	}
	if !strings.Contains(shown, "synthetic-plain-") {
		t.Errorf("a plain value is missing with ShowValues")
	}
	if strings.Contains(hidden, "synthetic-plain-") {
		t.Errorf("a plain value appears without ShowValues")
	}
}

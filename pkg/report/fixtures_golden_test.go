package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// TestGolden_BroadFixtures pins the three report formats for fixtures that widen the dataset beyond
// a single provider and a single format version.
func TestGolden_BroadFixtures(t *testing.T) {
	fixtures := []struct {
		fixture string
		prefix  string
	}{
		{"multi-provider.json", "multi_provider"},
		{"legacy-format.json", "legacy_format"},
	}
	formatters := []struct {
		ext string
		f   Formatter
	}{
		{"markdown", &MarkdownFormatter{}},
		{"text", &TextFormatter{}},
		{"json", &JSONFormatter{}},
	}

	for _, fx := range fixtures {
		plan, summary := loadPlan(t, fx.fixture)
		for _, fm := range formatters {
			t.Run(fx.prefix+"/"+fm.ext, func(t *testing.T) {
				got := assertDeterministic(t, fm.f, plan, summary)
				assertGolden(t, fm.ext+"_"+fx.prefix+".golden", got)
			})
		}
	}
}

// TestMultiProvider_SameNameAcrossTypes checks that resources sharing the name "main" under
// different providers all show up, each under its own resource type.
func TestMultiProvider_SameNameAcrossTypes(t *testing.T) {
	plan, summary := loadPlan(t, "multi-provider.json")
	got := render(t, &MarkdownFormatter{}, plan, summary)

	for _, typ := range []string{
		"aws_instance", "azurerm_resource_group", "azurerm_linux_virtual_machine", "google_compute_instance",
		"google_storage_bucket", "kubernetes_deployment", "datadog_monitor", "cloudflare_record",
	} {
		if !strings.Contains(got, "`"+typ+"`") {
			t.Errorf("markdown report misses resource type %q", typ)
		}
	}
	if strings.Contains(got, "untouched") {
		t.Errorf("markdown report lists the no-op resource")
	}
}

// TestSVG_ArchitectureEveryPlan draws every plan of testdata/plans that the parser accepts in the
// architecture view, without error and with well-formed output (SC-005). The real plans with boolean
// sensitivity flags are loaded through loadRealPlan (Known Gap of spec 001).
func TestSVG_ArchitectureEveryPlan(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "plans", "*", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no plan found: %v", err)
	}
	rootFiles, _ := filepath.Glob(filepath.Join("..", "..", "testdata", "plans", "*.json"))
	for _, f := range append(files, rootFiles...) {
		rel, _ := filepath.Rel(filepath.Join("..", "..", "testdata", "plans"), f)
		t.Run(rel, func(t *testing.T) {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := terraform.NewParser().Parse(data); err != nil {
				plan := tryLoadRealPlan(rel)
				if plan == nil {
					t.Skipf("the parser rejects this plan: %v", err)
				}
			}
			plan := loadRealPlan(t, filepath.ToSlash(rel))
			doc := renderSVG(t, plan, SVGOptions{View: diagram.ViewArchitecture})
			assertWellFormed(t, doc)
		})
	}
}

// tryLoadRealPlan reports whether loadRealPlan would succeed, without failing the test.
func tryLoadRealPlan(rel string) *terraform.Plan {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "plans", rel))
	if err != nil {
		return nil
	}
	var doc map[string]any
	if json.Unmarshal(data, &doc) != nil {
		return nil
	}
	delete(doc, "output_changes")
	changes, _ := doc["resource_changes"].([]any)
	for _, c := range changes {
		cm, ok := c.(map[string]any)
		if !ok {
			return nil
		}
		change, ok := cm["change"].(map[string]any)
		if !ok {
			return nil
		}
		for _, key := range []string{"before_sensitive", "after_sensitive", "after_unknown"} {
			if _, isBool := change[key].(bool); isBool {
				delete(change, key)
			}
		}
	}
	data, _ = json.Marshal(doc)
	plan, err := terraform.NewParser().Parse(data)
	if err != nil {
		return nil
	}
	return plan
}

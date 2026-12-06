package main

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// importsOf returns the import paths of the non-test Go files of a directory.
func importsOf(t *testing.T, dir string) map[string][]string {
	t.Helper()

	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", f, err)
		}
		for _, imp := range parsed.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			out[f] = append(out[f], path)
		}
	}
	return out
}

// FR-021: the tool is offline and read-only, and the layers keep their direction.
func TestLayering_NoNetworkNoExecAndLayerDirection(t *testing.T) {
	const module = "github.com/germainlefebvre4/tf2report/"
	forbiddenEverywhere := map[string]bool{"net": true, "net/http": true, "os/exec": true}
	tests := []struct {
		dir       string
		forbidden []string // module packages this directory must not import
	}{
		{"../../pkg/diagram", []string{"pkg/report", "pkg/config"}},
		{"../../pkg/config", []string{"pkg/report", "pkg/diagram"}},
		{"../../pkg/report", nil},
		{"../../pkg/terraform", []string{"pkg/report", "pkg/diagram", "pkg/config"}},
		{".", nil},
	}
	for _, tc := range tests {
		t.Run(tc.dir, func(t *testing.T) {
			for file, imports := range importsOf(t, tc.dir) {
				for _, imp := range imports {
					if forbiddenEverywhere[imp] {
						t.Errorf("%s imports %s", file, imp)
					}
					for _, f := range tc.forbidden {
						if imp == module+f {
							t.Errorf("%s imports %s", file, imp)
						}
					}
				}
			}
		})
	}
}

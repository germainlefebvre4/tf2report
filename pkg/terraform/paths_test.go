package terraform

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestAttributePaths_Decode(t *testing.T) {
	str := func(k string) PathStep { return PathStep{Key: k} }
	idx := func(i int) PathStep { return PathStep{Index: i, IsIndex: true} }

	tests := []struct {
		name string
		json string
		want AttributePaths
	}{
		{"two paths", `[["ami"],["root_block_device",0,"volume_type"]]`,
			AttributePaths{{str("ami")}, {str("root_block_device"), idx(0), str("volume_type")}}},
		{"empty list", `[]`, nil},
		{"null", `null`, nil},
		{"text", `"text"`, nil},
		{"fraction ignored", `[["a"],[1.5]]`, AttributePaths{{str("a")}}},
		{"bool ignored", `[[true]]`, nil},
		{"object ignored", `[{"a":1}]`, nil},
		{"negative index ignored", `[["a"],[-1]]`, AttributePaths{{str("a")}}},
		{"empty path ignored", `[[],["b"]]`, AttributePaths{{str("b")}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got AttributePaths
			if err := json.Unmarshal([]byte(tt.json), &got); err != nil {
				t.Fatalf("Unmarshal() error = %v, want none", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("paths = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParse_ReplacePaths(t *testing.T) {
	tests := []struct {
		name  string
		field string
		want  int
	}{
		{"absent", ``, 0},
		{"valid", `,"replace_paths":[["ami"],["a",1]]`, 2},
		{"unexpected shape", `,"replace_paths":"nope"`, 0},
		{"mixed", `,"replace_paths":[["ami"],[true]]`, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := `{"format_version":"1.2","terraform_version":"1.9.0","resource_changes":[{"address":"aws_instance.a",` +
				`"mode":"managed","type":"aws_instance","name":"a","provider_name":"p","change":{"actions":["delete","create"],` +
				`"before":{},"after":{}` + tt.field + `}}]}`
			got, err := NewParser().Parse([]byte(plan))
			if err != nil {
				t.Fatalf("Parse() error = %v, want none", err)
			}
			if n := len(got.ResourceChanges[0].Change.ReplacePaths); n != tt.want {
				t.Errorf("len(ReplacePaths) = %d, want %d", n, tt.want)
			}
		})
	}
}

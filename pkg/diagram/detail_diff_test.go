package diagram

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// decode parses a JSON literal into the generic tree the parser produces.
func decode(t *testing.T, s string) any {
	t.Helper()
	if s == "" {
		return nil
	}
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("bad test JSON %q: %v", s, err)
	}
	return v
}

func TestChangedPaths(t *testing.T) {
	type want struct {
		path string
		kind AttrKind
	}
	tests := []struct {
		name                   string
		before, after, unknown string
		want                   []want
	}{
		{"changed scalar", `{"a":1}`, `{"a":2}`, ``, []want{{"a", AttrChanged}}},
		{"equal not listed", `{"a":1,"b":"x"}`, `{"a":1,"b":"x"}`, ``, nil},
		{"nested path", `{"a":{"b":[{"x":1},{"x":2},{"c":1}]}}`, `{"a":{"b":[{"x":1},{"x":2},{"c":2}]}}`, ``,
			[]want{{"a.b[2].c", AttrChanged}}},
		{"added key", `{"a":1}`, `{"a":1,"b":2}`, ``, []want{{"b", AttrAdded}}},
		{"removed key", `{"a":1,"b":2}`, `{"a":1}`, ``, []want{{"b", AttrRemoved}}},
		{"null before counts as absent", `{"a":null}`, `{"a":1}`, ``, []want{{"a", AttrAdded}}},
		{"null after counts as absent", `{"a":1}`, `{"a":null}`, ``, []want{{"a", AttrRemoved}}},
		{"added map is one path", `{}`, `{"tags":{"a":"1","b":"2"}}`, ``, []want{{"tags", AttrAdded}}},
		{"removed list is one path", `{"l":[1,2,3]}`, `{}`, ``, []want{{"l", AttrRemoved}}},
		{"both maps descend", `{"tags":{"a":"1"}}`, `{"tags":{"a":"2","b":"3"}}`, ``,
			[]want{{"tags.a", AttrChanged}, {"tags.b", AttrAdded}}},
		{"both lists descend", `{"l":[1,2,3]}`, `{"l":[1,2,3,4]}`, ``, []want{{"l[3]", AttrAdded}}},
		{"scalar versus composite", `{"a":1}`, `{"a":{"b":1}}`, ``, []want{{"a", AttrChanged}}},
		{"unknown leaf", `{"ami":"x"}`, `{"ami":"x"}`, `{"ami":true}`, []want{{"ami", AttrUnknown}}},
		{"unknown absent from after", `{"id":"x"}`, `{}`, `{"id":true}`, []want{{"id", AttrUnknown}}},
		{"unknown false ignored", `{"a":1}`, `{"a":1}`, `{"a":false}`, nil},
		{"unknown nested", `{"r":[{"v":1}]}`, `{"r":[{"v":1}]}`, `{"r":[{"v":true}]}`, []want{{"r[0].v", AttrUnknown}}},
		{"sorted by path", `{"z":1,"a":1,"m":1}`, `{"z":2,"a":2,"m":2}`, ``,
			[]want{{"a", AttrChanged}, {"m", AttrChanged}, {"z", AttrChanged}}},
		{"same name at two depths", `{"name":1,"x":{"name":1}}`, `{"name":2,"x":{"name":2}}`, ``,
			[]want{{"name", AttrChanged}, {"x.name", AttrChanged}}},
		{"nil before", ``, `{"a":1}`, ``, nil},
		{"nil after", `{"a":1}`, ``, ``, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := changedPaths(decode(t, tt.before), decode(t, tt.after), decode(t, tt.unknown))
			var gotW []want
			for _, e := range got {
				gotW = append(gotW, want{e.text(), e.kind})
			}
			if !reflect.DeepEqual(gotW, tt.want) {
				t.Errorf("changedPaths() = %v, want %v", gotW, tt.want)
			}
		})
	}
}

func TestChangedPaths_NilMaps(t *testing.T) {
	var nilMap map[string]interface{}
	if got := changedPaths(nilMap, map[string]interface{}{"a": 1.0}, nilMap); len(got) != 1 || got[0].kind != AttrAdded {
		t.Errorf("changedPaths(nil map, map) = %v, want one added path", got)
	}
}

func TestLookup(t *testing.T) {
	tree := decode(t, `{"a":{"b":[10,{"c":"x"}]},"n":null}`)
	key := func(k string) terraform.PathStep { return terraform.PathStep{Key: k} }
	idx := func(i int) terraform.PathStep { return terraform.PathStep{Index: i, IsIndex: true} }
	tests := []struct {
		name   string
		path   []terraform.PathStep
		want   any
		wantOK bool
	}{
		{"map value", []terraform.PathStep{key("a"), key("b"), idx(1), key("c")}, "x", true},
		{"list element", []terraform.PathStep{key("a"), key("b"), idx(0)}, 10.0, true},
		{"null present", []terraform.PathStep{key("n")}, nil, true},
		{"missing key", []terraform.PathStep{key("zz")}, nil, false},
		{"index out of range", []terraform.PathStep{key("a"), key("b"), idx(9)}, nil, false},
		{"key on list", []terraform.PathStep{key("a"), key("b"), key("c")}, nil, false},
		{"index on map", []terraform.PathStep{key("a"), idx(0)}, nil, false},
		{"empty path", nil, tree, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := lookup(tree, tt.path)
			if ok != tt.wantOK || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("lookup() = (%v, %v), want (%v, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

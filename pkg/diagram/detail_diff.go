package diagram

import (
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// diffEntry is one attribute path that differs between before and after.
type diffEntry struct {
	steps []terraform.PathStep
	kind  AttrKind
}

// text returns the path as a.b[2].c.
func (e diffEntry) text() string { return pathText(e.steps) }

// pathText writes a path with dots for keys and brackets for indexes.
func pathText(steps []terraform.PathStep) string {
	var b strings.Builder
	for i, s := range steps {
		switch {
		case s.IsIndex:
			b.WriteString("[" + strconv.Itoa(s.Index) + "]")
		case i == 0:
			b.WriteString(s.Key)
		default:
			b.WriteString("." + s.Key)
		}
	}
	return b.String()
}

// lookup returns the value at a path in a decoded JSON tree. ok is false when a
// step does not exist; a JSON null gives (nil, true).
func lookup(tree any, path []terraform.PathStep) (value any, ok bool) {
	value = tree
	for _, s := range path {
		value, ok = child(value, s)
		if !ok {
			return nil, false
		}
	}
	return value, true
}

// changedPaths lists the attribute paths that differ between before and after,
// sorted by path (research R-002). unknown is the decoded after_unknown tree.
func changedPaths(before, after, unknown any) []diffEntry {
	var out []diffEntry
	walkDiff(before, after, unknown, nil, &out)
	sort.Slice(out, func(i, j int) bool { return out[i].text() < out[j].text() })
	return out
}

// walkDiff compares one node of the two trees and appends what differs.
func walkDiff(before, after, unknown any, steps []terraform.PathStep, out *[]diffEntry) {
	add := func(kind AttrKind) {
		if len(steps) > 0 {
			*out = append(*out, diffEntry{steps: append([]terraform.PathStep(nil), steps...), kind: kind})
		}
	}
	bm, bIsMap := before.(map[string]interface{})
	am, aIsMap := after.(map[string]interface{})
	bl, bIsList := before.([]interface{})
	al, aIsList := after.([]interface{})
	switch {
	case unknown == true: //nolint:gocritic // comparing an interface with the constant true is intended
		add(AttrUnknown)
	case bIsMap && aIsMap:
		for _, key := range unionKeys(bm, am, unknown) {
			s := terraform.PathStep{Key: key}
			walkDiff(bm[key], am[key], unknownChild(unknown, s), append(steps, s), out)
		}
	case bIsList && aIsList:
		n := max(len(bl), len(al), unknownLen(unknown))
		for i := 0; i < n; i++ {
			s := terraform.PathStep{Index: i, IsIndex: true}
			walkDiff(at(bl, i), at(al, i), unknownChild(unknown, s), append(steps, s), out)
		}
	case containsTrue(unknown):
		add(AttrUnknown)
	case before == nil && after == nil:
	case before == nil:
		add(AttrAdded)
	case after == nil:
		add(AttrRemoved)
	case !reflect.DeepEqual(before, after):
		add(AttrChanged)
	}
}

// at returns list[i], or nil when i is out of range.
func at(list []interface{}, i int) any {
	if i < len(list) {
		return list[i]
	}
	return nil
}

// unknownChild returns the after_unknown subtree of one step, nil if none.
func unknownChild(unknown any, s terraform.PathStep) any {
	v, _ := child(unknown, s)
	return v
}

func unknownLen(unknown any) int {
	if l, ok := unknown.([]interface{}); ok {
		return len(l)
	}
	return 0
}

// unionKeys returns the sorted keys of both maps and of the unknown tree.
func unionKeys(before, after map[string]interface{}, unknown any) []string {
	set := make(map[string]bool, len(before)+len(after))
	for k := range before {
		set[k] = true
	}
	for k := range after {
		set[k] = true
	}
	if um, ok := unknown.(map[string]interface{}); ok {
		for k := range um {
			set[k] = true
		}
	}
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

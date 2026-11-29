package diagram

import (
	"sort"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// AttrKind tells how an attribute differs between the two sides of a change.
type AttrKind int

// Attribute kinds.
const (
	AttrChanged AttrKind = iota // present on both sides with a different value
	AttrAdded                   // present after only
	AttrRemoved                 // present before only
	AttrUnknown                 // new value known after apply
)

// String returns the lower-case name of the kind.
func (k AttrKind) String() string {
	switch k {
	case AttrAdded:
		return "added"
	case AttrRemoved:
		return "removed"
	case AttrUnknown:
		return "unknown"
	default:
		return "changed"
	}
}

// Class is the sensitivity class of an attribute.
type Class int

// Sensitivity classes.
const (
	ClassPlain     Class = iota // no mark, name not secret-looking
	ClassSensitive              // marked sensitive by the plan
	ClassMasked                 // secret-looking name
)

// String returns the lower-case name of the class.
func (c Class) String() string {
	switch c {
	case ClassSensitive:
		return "sensitive"
	case ClassMasked:
		return "masked"
	default:
		return "plain"
	}
}

// Attribute is one attribute named by a Detail.
//
// Old and New are plain one-line text (not escaped) and are empty for a
// sensitive or masked attribute, and for every attribute unless
// Options.ShowValues is set. New is always empty for AttrUnknown.
type Attribute struct {
	Path  string // a.b[2].c: dots for keys, brackets for indexes
	Kind  AttrKind
	Class Class
	Old   string
	New   string
}

// Detail is what the diagram may say about why one resource changes. It is set
// on update and replace nodes only.
type Detail struct {
	// Reason is the reason of a replacement in plain words, never empty for a
	// replace node; empty for an update.
	Reason string
	// Attributes are the attributes that differ (update) or that force the
	// replacement (replace), sorted by Path.
	Attributes []Attribute
}

// buildDetail computes the Detail of an update or replace change; other
// statuses have none. The class of an attribute is decided before any value is
// read, so a value that must not be shown is never copied.
func buildDetail(rc terraform.ResourceChange, opts Options) *Detail {
	switch statusOf(rc) {
	case StatusUpdate:
		entries := changedPaths(rc.Change.Before, rc.Change.After, rc.Change.AfterUnknown)
		return &Detail{Attributes: attributesOf(rc, entries, opts)}
	case StatusReplace:
		return &Detail{Reason: reasonWords(rc.ActionReason), Attributes: attributesOf(rc, forcingEntries(rc), opts)}
	default:
		return nil
	}
}

// forcingEntries turns replace_paths into entries. A path declared by the plan
// is never dropped: its kind follows its presence on the two sides.
func forcingEntries(rc terraform.ResourceChange) []diffEntry {
	seen := make(map[string]bool)
	var out []diffEntry
	for _, steps := range rc.Change.ReplacePaths {
		e := diffEntry{steps: steps, kind: forcingKind(rc, steps)}
		if !seen[e.text()] {
			seen[e.text()] = true
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].text() < out[j].text() })
	return out
}

func forcingKind(rc terraform.ResourceChange, steps []terraform.PathStep) AttrKind {
	if marked(rc.Change.AfterUnknown, steps) {
		return AttrUnknown
	}
	b, _ := lookup(rc.Change.Before, steps)
	a, _ := lookup(rc.Change.After, steps)
	switch {
	case b == nil && a != nil:
		return AttrAdded
	case b != nil && a == nil:
		return AttrRemoved
	default:
		return AttrChanged
	}
}

// attributesOf gives each entry its class, then, only when the class is plain and
// values were requested, its shortened previous and new values.
func attributesOf(rc terraform.ResourceChange, entries []diffEntry, opts Options) []Attribute {
	attrs := make([]Attribute, 0, len(entries))
	for _, e := range entries {
		a := Attribute{
			Path:  e.text(),
			Kind:  e.kind,
			Class: classOf(rc.Change.BeforeSensitive, rc.Change.AfterSensitive, e.steps),
		}
		if opts.ShowValues && a.Class == ClassPlain {
			a.Old, a.New = valuesOf(rc, e)
		}
		attrs = append(attrs, a)
	}
	return attrs
}

// valuesOf reads the displayed values of a plain attribute. A value is read only
// where the kind says it exists; the new value of an unknown attribute stays empty.
func valuesOf(rc terraform.ResourceChange, e diffEntry) (oldValue, newValue string) {
	if e.kind != AttrAdded {
		if v, ok := lookup(rc.Change.Before, e.steps); ok {
			oldValue = displayValue(v)
		}
	}
	if e.kind != AttrRemoved && e.kind != AttrUnknown {
		if v, ok := lookup(rc.Change.After, e.steps); ok {
			newValue = displayValue(v)
		}
	}
	return oldValue, newValue
}

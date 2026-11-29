package report

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

// Fixed limits of a tooltip (research R-008). The complete address is never cut,
// so an address longer than the bound wins over it.
const (
	maxAttributes   = 10
	maxTooltipRunes = 1500
)

// nodeTooltip writes the tooltip of a node: its complete address, its status
// and, for an update or a replacement, the attributes that explain the change.
// showValues tells whether values were requested; it only decides the masked tag,
// since a Detail carries no value that must not be shown.
func nodeTooltip(n *diagram.Node, showValues bool) string {
	head := []string{n.Address, "Status: " + statusStyles[n.Status].label}
	d := n.Detail
	if d == nil {
		return strings.Join(head, "\n")
	}
	var attrs []string
	for _, a := range d.Attributes {
		attrs = append(attrs, attributeLine(a, showValues))
	}
	if n.Status == diagram.StatusReplace {
		head = append(head, "Reason: "+d.Reason)
		if len(attrs) == 0 {
			return strings.Join(append(head, "The plan gives no attribute that forces the replacement."), "\n")
		}
		head = append(head, "Forces replacement ("+strconv.Itoa(len(attrs))+"):")
	} else {
		if len(attrs) == 0 {
			return strings.Join(append(head, "No attribute difference is reported by the plan."), "\n")
		}
		head = append(head, "Changed attributes ("+strconv.Itoa(len(attrs))+"):")
	}
	return strings.Join(append(head, fitLines(head, attrs)...), "\n")
}

// fitLines keeps the attribute lines that fit the count and the rune budget and
// adds "and M more" for the others.
func fitLines(head, attrs []string) []string {
	used := utf8.RuneCountInString(strings.Join(head, "\n"))
	var out []string
	for i, line := range attrs {
		cost := utf8.RuneCountInString(line) + 1
		more := 0
		if i+1 < len(attrs) {
			more = utf8.RuneCountInString("and "+strconv.Itoa(len(attrs))+" more") + 1
		}
		if i >= maxAttributes || used+cost+more > maxTooltipRunes {
			break
		}
		out = append(out, line)
		used += cost
	}
	if rest := len(attrs) - len(out); rest > 0 {
		out = append(out, "and "+strconv.Itoa(rest)+" more")
	}
	return out
}

// attributeLine writes "- path (tags): values".
func attributeLine(a diagram.Attribute, showValues bool) string {
	line := "- " + a.Path
	if tags := attributeTags(a, showValues); len(tags) > 0 {
		line += " (" + strings.Join(tags, ", ") + ")"
	}
	if showValues && a.Class == diagram.ClassPlain {
		line += valueText(a)
	}
	return line
}

// attributeTags lists the tags of an attribute in the contract order.
func attributeTags(a diagram.Attribute, showValues bool) []string {
	var tags []string
	switch a.Kind {
	case diagram.AttrAdded:
		tags = append(tags, "added")
	case diagram.AttrRemoved:
		tags = append(tags, "removed")
	case diagram.AttrUnknown:
		tags = append(tags, "known after apply")
	}
	switch a.Class {
	case diagram.ClassSensitive:
		tags = append(tags, "sensitive")
	case diagram.ClassMasked:
		if showValues {
			tags = append(tags, "masked")
		}
	}
	return tags
}

// valueText writes the ": old -> new" part of a plain attribute.
func valueText(a diagram.Attribute) string {
	switch a.Kind {
	case diagram.AttrAdded:
		return optional(a.New)
	case diagram.AttrRemoved:
		return optional(a.Old)
	case diagram.AttrUnknown:
		if a.Old != "" {
			return ": " + a.Old + " -> known after apply"
		}
		return ""
	default:
		if a.Old == "" && a.New == "" {
			return ""
		}
		return ": " + a.Old + " -> " + a.New
	}
}

func optional(v string) string {
	if v == "" {
		return ""
	}
	return ": " + v
}

// containerTooltip writes the complete label of a container: the provider name,
// or the full module instance path.
func containerTooltip(c *diagram.Container) string {
	if c.Kind == diagram.KindModule && c.Path != "" {
		return c.Path
	}
	return c.Label
}

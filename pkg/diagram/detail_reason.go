package diagram

import "strings"

// reasonTable maps the action_reason of a replacement to plain words.
var reasonTable = map[string]string{
	"replace_because_tainted":       "the resource is tainted",
	"replace_because_cannot_update": "the change cannot be applied in place",
	"replace_by_request":            "the replacement was requested",
	"replace_by_triggers":           "a replacement trigger changed",
}

// reasonWords turns an action_reason into plain words. An unknown reason keeps
// its identifier with underscores replaced by spaces; an empty one says the plan
// gives none.
func reasonWords(actionReason string) string {
	if actionReason == "" {
		return "the plan gives no reason"
	}
	if w, ok := reasonTable[actionReason]; ok {
		return w
	}
	return strings.ReplaceAll(actionReason, "_", " ")
}

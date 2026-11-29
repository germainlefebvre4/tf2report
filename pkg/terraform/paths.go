package terraform

import "encoding/json"

// PathStep is one step of an attribute path: an attribute name (Key) or a
// list index (Index). IsIndex tells which one is meaningful.
type PathStep struct {
	Key     string
	Index   int
	IsIndex bool
}

// AttributePaths is a list of attribute paths, as found in replace_paths.
//
// Decoding is tolerant: a value of an unexpected shape is ignored and never
// makes the plan fail to parse.
type AttributePaths [][]PathStep

// UnmarshalJSON decodes a list of paths and keeps only the valid ones. It
// never returns an error.
func (p *AttributePaths) UnmarshalJSON(data []byte) error {
	*p = nil
	var raw []json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil //nolint:nilerr // tolerant by design: malformed input yields no path
	}
	for _, entry := range raw {
		if path, ok := decodePath(entry); ok {
			*p = append(*p, path)
		}
	}
	return nil
}

// decodePath decodes one path: a non-empty list of strings and whole numbers.
func decodePath(entry json.RawMessage) ([]PathStep, bool) {
	var steps []interface{}
	if err := json.Unmarshal(entry, &steps); err != nil || len(steps) == 0 {
		return nil, false
	}
	path := make([]PathStep, 0, len(steps))
	for _, s := range steps {
		switch v := s.(type) {
		case string:
			path = append(path, PathStep{Key: v})
		case float64:
			if v != float64(int(v)) || v < 0 {
				return nil, false
			}
			path = append(path, PathStep{Index: int(v), IsIndex: true})
		default:
			return nil, false
		}
	}
	return path, true
}

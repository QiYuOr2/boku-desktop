package kit

import (
	"encoding/json"
	"fmt"
)

// DecodeSectionKey decodes a single key from a flat settings section map into out.
// Missing keys leave out untouched so callers retain their defaults.
func DecodeSectionKey(values map[string]json.RawMessage, key string, out any) error {
	raw, present := values[key]
	if !present {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	return nil
}

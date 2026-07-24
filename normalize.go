package zend

import "encoding/json"

// normalizeID recursively renames "_id" keys to "id", mirroring the Node SDK's
// normalizeResponse. Unknown keys such as "__v" need no handling here: they are
// ignored automatically when the result is unmarshaled into a typed struct.
func normalizeID(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			key := k
			if k == "_id" {
				key = "id"
			}
			out[key] = normalizeID(val)
		}
		return out
	case []any:
		for i := range t {
			t[i] = normalizeID(t[i])
		}
		return t
	default:
		return v
	}
}

// normalizeBody applies normalizeID to a JSON response body. Empty or non-JSON
// bodies are returned unchanged.
func normalizeBody(raw []byte) []byte {
	if len(raw) == 0 {
		return raw
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return raw
	}
	out, err := json.Marshal(normalizeID(v))
	if err != nil {
		return raw
	}
	return out
}

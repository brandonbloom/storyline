package storyline

import (
	"encoding/json"
)

// Value represents a parsed token value.
type Value struct {
	Raw    string
	JSON   any
	IsJSON bool
}

// V creates a bare string value.
func V(raw string) Value {
	return Value{Raw: raw}
}

// VJSON creates a JSON literal value.
func VJSON(v any) Value {
	return Value{JSON: v, IsJSON: true}
}

func (v Value) encode() (string, error) {
	if !v.IsJSON {
		return v.Raw, nil
	}
	data, err := json.Marshal(v.JSON)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

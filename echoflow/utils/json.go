package utils

import (
	"encoding/json"
)

// ToJSON converts any value to a JSON string
func ToJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
		// return fmt.Sprintf("error marshaling to JSON: %v", err)
	}
	return string(b)
}

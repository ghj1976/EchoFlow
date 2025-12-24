package utils

import (
	"encoding/json"
	"time"
)

type LogEntry struct {
	Time time.Time      `json:"time"` // 日志时间
	Key  string         `json:"key"`  // 日志Key
	ID   string         `json:"id"`   // 日志ID
	Body map[string]any `json:"body"` // 日志内容Body
}

// ToJSON serializes the LogEntry to a single-line JSON string
func (l *LogEntry) ToJSON() string {
	b, err := json.Marshal(l)
	if err != nil {
		return ""
	}
	return string(b)
}

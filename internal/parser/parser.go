package parser

import (
	"strconv"
	"strings"
)

// Event 是一条解析后的 Windows 日志事件。
type Event struct {
	Timestamp string
	Level     string
	EventID   int
	Source    string
	Message   string
	Host      string
	User      string
}

// ParseLine 将 `key=value` 的日志行解析为 Event。
func ParseLine(line string) (Event, bool) {
	var e Event
	parts := strings.Split(line, "|")
	if len(parts) < 7 {
		return Event{}, false
	}
	for _, p := range parts {
		kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "ts":
			e.Timestamp = kv[1]
		case "lvl":
			e.Level = kv[1]
		case "eid":
			id, err := strconv.Atoi(kv[1])
			if err != nil {
				return Event{}, false
			}
			e.EventID = id
		case "src":
			e.Source = kv[1]
		case "msg":
			e.Message = kv[1]
		case "host":
			e.Host = kv[1]
		case "user":
			e.User = kv[1]
		}
	}
	if e.EventID == 0 || e.Timestamp == "" {
		return Event{}, false
	}
	return e, true
}

package pipeline

import "windowslog-fenxi/internal/parser"

// Stats 汇总处理后的日志统计。
type Stats struct {
	Total      int
	ByLevel    map[string]int
	BySource   map[string]int
	ByEventID  map[int]int
	ByUser     map[string]int
	ErrorCount int
}

// Process 对日志事件执行简单聚合。
func Process(events []parser.Event) Stats {
	s := Stats{
		ByLevel:   make(map[string]int),
		BySource:  make(map[string]int),
		ByEventID: make(map[int]int),
		ByUser:    make(map[string]int),
	}
	for _, e := range events {
		s.Total++
		s.ByLevel[e.Level]++
		s.BySource[e.Source]++
		s.ByEventID[e.EventID]++
		s.ByUser[e.User]++
		if e.Level == "ERROR" {
			s.ErrorCount++
		}
	}
	return s
}

package pipeline

import (
	"fmt"
	"testing"
	"windowslog-fenxi/internal/parser"
)

func genEvents(total int) []parser.Event {
	events := make([]parser.Event, 0, total)
	levels := []string{"INFO", "WARN", "ERROR"}
	sources := []string{"Security", "DirectoryService", "EventLog", "Kerberos"}
	users := []string{"alice", "bob", "charlie", "dave", "eve", "mallory"}
	for i := 0; i < total; i++ {
		events = append(events, parser.Event{
			Timestamp: fmt.Sprintf("2026-05-27T12:%02d:%02dZ", (i/60)%60, i%60),
			Level:     levels[i%len(levels)],
			EventID:   4600 + (i % 80),
			Source:    sources[i%len(sources)],
			Message:   "Synthetic event for benchmark",
			Host:      fmt.Sprintf("dc%02d", (i%30)+1),
			User:      users[i%len(users)],
		})
	}
	return events
}

func BenchmarkProcess(b *testing.B) {
	events := genEvents(200000)
	b.ReportAllocs()
	if len(events) == 0 {
		b.Fatal("empty events")
	}
	b.SetBytes(int64(len(events) * 128))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := Process(events)
		if s.Total != len(events) {
			b.Fatalf("unexpected total=%d", s.Total)
		}
	}
}

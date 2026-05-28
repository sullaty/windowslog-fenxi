package parser

import (
	"fmt"
	"strings"
	"testing"
)

var sampleLogs []string

func init() {
	base := []string{
		"ts=2026-05-27T12:00:01Z|lvl=INFO|eid=4624|src=Security|msg=An account was successfully logged on|host=dc01|user=alice",
		"ts=2026-05-27T12:00:02Z|lvl=WARN|eid=4720|src=DirectoryService|msg=A user account was created|host=dc01|user=bob",
		"ts=2026-05-27T12:00:03Z|lvl=ERROR|eid=1102|src=EventLog|msg=The audit log was cleared|host=dc02|user=charlie",
	}
	sampleLogs = make([]string, 0, 150000)
	for i := 0; i < 50000; i++ {
		for _, l := range base {
			l = strings.Replace(l, "dc01", fmt.Sprintf("dc%02d", (i%20)+1), 1)
			sampleLogs = append(sampleLogs, l)
		}
	}
}

func BenchmarkParseLine(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(sampleLogs[0])))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		line := sampleLogs[i%len(sampleLogs)]
		if _, ok := ParseLine(line); !ok {
			b.Fatalf("parse failed")
		}
	}
}

package audit

import (
	"cry-053/internal/domain"
	"encoding/json"
	"io"
	"sync"
)

type Logger struct {
	mu  sync.Mutex
	out io.Writer
}

func NewLogger(out io.Writer) *Logger { return &Logger{out: out} }
func (l *Logger) Write(e domain.AuditEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.out != nil {
		_ = json.NewEncoder(l.out).Encode(e)
	}
}

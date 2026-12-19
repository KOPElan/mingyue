package audit

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Entry represents a single structured security/privileged operation audit record.
type Entry struct {
	Timestamp  time.Time `json:"timestamp"`
	Actor      string    `json:"actor"`
	Source     string    `json:"source"`
	Feature    string    `json:"feature,omitempty"`
	Action     string    `json:"action"`
	Target     string    `json:"target,omitempty"`
	Status     string    `json:"status"` // "success" | "denied" | "error"
	Detail     string    `json:"detail,omitempty"`
	DurationMs int64     `json:"duration_ms,omitempty"`
}

// Logger records and queries structured audit events.
type Logger interface {
	Record(entry Entry) error
	Recent(limit int) ([]Entry, error)
}

// FileLogger appends JSONL audit records to a protected file on disk.
type FileLogger struct {
	mu   sync.Mutex
	path string
}

// NewFileLogger creates a JSONL audit logger at path, creating parent directories if needed.
func NewFileLogger(path string) *FileLogger {
	return &FileLogger{path: path}
}

// Record appends an audit entry atomically under a mutex.
func (l *FileLogger) Record(entry Entry) error {
	if l == nil || l.path == "" {
		return nil
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	data = append(data, '\n')

	l.mu.Lock()
	defer l.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(l.path), 0o770); err != nil {
		return err
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o660)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(data)
	return err
}

// Recent returns up to limit most recent audit entries in newest-first order.
func (l *FileLogger) Recent(limit int) ([]Entry, error) {
	if l == nil || l.path == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = 50
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	f, err := os.Open(l.path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Entry{}, nil
		}
		return nil, err
	}
	defer f.Close()

	var all []Entry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var e Entry
		if err := json.Unmarshal(line, &e); err == nil {
			all = append(all, e)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Reverse to return newest-first, capped at limit.
	n := len(all)
	if limit > n {
		limit = n
	}
	res := make([]Entry, 0, limit)
	for i := n - 1; i >= n-limit; i-- {
		res = append(res, all[i])
	}
	return res, nil
}

package tools

import (
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
)

// File record to track when files were read/written
type fileRecord struct {
	path      string
	readTime  time.Time
	writeTime time.Time
}

var (
	fileRecords     = make(map[string]fileRecord)
	fileRecordMutex sync.RWMutex
)

func normaliseFileRecordKey(path string) string {
	p := strings.TrimSpace(path)
	if p == "" {
		return ""
	}
	if !filepath.IsAbs(p) {
		if wd := config.WorkingDirectory(); wd != "" {
			p = filepath.Join(wd, p)
		}
	}
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" {
		p = strings.ToLower(p)
	}
	return p
}

func recordFileRead(path string) {
	key := normaliseFileRecordKey(path)
	if key == "" {
		return
	}
	fileRecordMutex.Lock()
	defer fileRecordMutex.Unlock()

	record, exists := fileRecords[key]
	if !exists {
		record = fileRecord{path: key}
	}
	record.readTime = time.Now()
	fileRecords[key] = record
}

func getLastReadTime(path string) time.Time {
	key := normaliseFileRecordKey(path)
	if key == "" {
		return time.Time{}
	}
	fileRecordMutex.RLock()
	defer fileRecordMutex.RUnlock()

	record, exists := fileRecords[key]
	if !exists {
		return time.Time{}
	}
	return record.readTime
}

func recordFileWrite(path string) {
	key := normaliseFileRecordKey(path)
	if key == "" {
		return
	}
	fileRecordMutex.Lock()
	defer fileRecordMutex.Unlock()

	record, exists := fileRecords[key]
	if !exists {
		record = fileRecord{path: key}
	}
	record.writeTime = time.Now()
	fileRecords[key] = record
}

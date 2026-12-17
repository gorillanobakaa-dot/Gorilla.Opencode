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

// fileRecordKey is one key per file: Windows paths differ only in letter case
// when a model spells the same file twice (C:/Work/a.go, c:/work/A.go), and a
// file read under one spelling was refused as "not read" under the other.
func fileRecordKey(path string) string {
	key := filepath.Clean(path)
	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}
	return key
}

func recordFileRead(path string) {
	key := normaliseFileRecordKey(path)
	if key == "" {
		return
	}
	fileRecordMutex.Lock()
	defer fileRecordMutex.Unlock()

	record, exists := fileRecords[fileRecordKey(path)]
	if !exists {
		record = fileRecord{path: key}
	}
	record.readTime = time.Now()
	fileRecords[fileRecordKey(path)] = record
}

func getLastReadTime(path string) time.Time {
	key := normaliseFileRecordKey(path)
	if key == "" {
		return time.Time{}
	}
	fileRecordMutex.RLock()
	defer fileRecordMutex.RUnlock()

	record, exists := fileRecords[fileRecordKey(path)]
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

	record, exists := fileRecords[fileRecordKey(path)]
	if !exists {
		record = fileRecord{path: key}
	}
	record.writeTime = time.Now()
	fileRecords[fileRecordKey(path)] = record
}

package tools

import (
	"context"

	"github.com/opencode-ai/opencode/internal/checkpoint"
)

// saveCheckpoint keeps the old content of path before a tool changes it, so
// /rewind can put it back (P149). It never fails the tool.
func saveCheckpoint(ctx context.Context, path string) {
	sessionID, messageID := GetContextValues(ctx)
	checkpoint.Save(sessionID, messageID, path)
}

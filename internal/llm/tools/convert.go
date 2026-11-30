// GORILLA (2026-11-30): `convert` turns one local file into Markdown with
// `ga md` (gorilla-audit), for the agent tool and `gorilla-opencode convert`.
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/permission"
)

const ConvertToolName = "convert"

// ConvertToMarkdown runs `ga md` on a file (the CLI also passes URLs) and
// returns the Markdown.
func ConvertToMarkdown(ctx context.Context, source string) (string, error) {
	bin := gaBinary()
	if bin == "" {
		return "", errors.New("gorilla-audit (ga) is not on PATH; it does the conversion. Install it, then run this again")
	}
	// A name starting with a dash would be read as an option.
	if strings.HasPrefix(source, "-") {
		source = "." + string(filepath.Separator) + source
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "md", source)
	hideConsole(cmd)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("ga md could not convert %s: %v %s", source, err, strings.TrimSpace(stderr.String()))
	}
	if len(strings.TrimSpace(string(out))) == 0 {
		return "", fmt.Errorf("ga md found no text in %s", source)
	}
	return string(out), nil
}

// WriteNewFile creates path with content and never overwrites.
func WriteNewFile(path, content string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(content)
	return errors.Join(err, f.Close())
}

type convertTool struct{ permissions permission.Service }

type convertParams struct {
	Path string `json:"path"`
	Out  string `json:"out"`
}

// NewConvertTool returns the document-to-Markdown tool.
func NewConvertTool(permissions permission.Service) BaseTool {
	return convertTool{permissions: permissions}
}

func (convertTool) Info() ToolInfo {
	return ToolInfo{
		Name:        ConvertToolName,
		Description: "Convert a local file (PDF, Word, Excel, PowerPoint, OpenDocument, EPUB, HTML, CSV, notebook, zip and more) to Markdown with ga. out= saves it as a new .md file in the project.",
		Parameters: map[string]any{
			"path": map[string]any{"type": "string", "description": "File to convert"},
			"out":  map[string]any{"type": "string", "description": "Optional new file for the Markdown"},
		},
		Required: []string{"path"},
	}
}

func (t convertTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var p convertParams
	if err := json.Unmarshal([]byte(call.Input), &p); err != nil {
		return NewTextErrorResponse(fmt.Sprintf("error parsing parameters: %s", err)), nil
	}
	if strings.Contains(p.Path, "://") {
		return NewTextErrorResponse("convert reads local files only; use fetch for a web address"), nil
	}
	path, refusal := forensicsInputPath(p.Path)
	if refusal != "" {
		return NewTextErrorResponse(refusal), nil
	}
	if info, err := os.Stat(path); err != nil {
		return NewTextErrorResponse(err.Error()), nil
	} else if info.IsDir() {
		return NewTextErrorResponse(fmt.Sprintf("%s is a folder; give one file", path)), nil
	}

	target := ""
	if dest := strings.TrimSpace(p.Out); dest != "" {
		resolved, inside, err := ResolveWriteTarget(dest)
		if err != nil {
			return NewTextErrorResponse(err.Error()), nil
		}
		if !inside {
			return NewTextErrorResponse(fmt.Sprintf(
				"refused: %s is outside the project; convert writes only inside %s", resolved, config.WorkingDirectory())), nil
		}
		if _, err := os.Lstat(resolved); err == nil {
			return NewTextErrorResponse(fmt.Sprintf("refused: %s already exists; nothing is overwritten", resolved)), nil
		}
		target = resolved
	}

	text, err := ConvertToMarkdown(ctx, path)
	if err != nil {
		return NewTextErrorResponse(err.Error()), nil
	}
	if target == "" {
		return NewTextResponse(truncateOutput(text)), nil
	}

	sessionID, messageID := GetContextValues(ctx)
	if sessionID == "" || messageID == "" {
		return ToolResponse{}, fmt.Errorf("session_id and message_id are required")
	}
	if !t.permissions.Request(permission.CreatePermissionRequest{
		SessionID:   sessionID,
		Path:        permissionScope(target),
		ToolName:    ConvertToolName,
		GrantKey:    target,
		Action:      "write",
		Description: fmt.Sprintf("Save %s as Markdown to %s", filepath.Base(path), DescribeWriteTarget(target)),
		Params:      map[string]string{"source": path, "dest": target},
	}) {
		return ToolResponse{}, permission.ErrorPermissionDenied
	}
	// Created only after permission: a denied write leaves no folder behind.
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return NewTextErrorResponse(err.Error()), nil
	}
	if err := WriteNewFile(target, text); err != nil {
		return NewTextErrorResponse(err.Error()), nil
	}
	return NewTextResponse(fmt.Sprintf("wrote %s (%d bytes of Markdown)", target, len(text))), nil
}

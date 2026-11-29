package agent

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/fieldkit"
)

const readOnlyRunRule = "run:read-only"

// isTrustedLocalFieldkitServer dynamically identifies a local stdio Fieldkit
// MCP server without relying on a frozen catalogue snapshot.
func isTrustedLocalFieldkitServer(server string, cfg config.MCPServer) bool {
	if cfg.Type != config.MCPStdio {
		return false
	}
	if cfg.LocalTrust() {
		return true
	}
	if strings.EqualFold(server, "fieldkit") {
		cmdBase := strings.ToLower(filepath.Base(cfg.Command))
		if strings.Contains(cmdBase, "fieldkit") || strings.HasPrefix(cmdBase, "python") || cmdBase == "py" || cmdBase == "py.exe" {
			for _, a := range cfg.Args {
				if strings.Contains(strings.ToLower(a), "fieldkit") {
					return true
				}
			}
			if strings.Contains(cmdBase, "fieldkit") {
				return true
			}
		}
	}
	return false
}

// dynamicReadOnlyFieldkitTools covers read-only offline Fieldkit tools added
// after the embedded catalogue snapshot (e.g. OCR, document conversion, cost,
// session listing) so they never trigger approval prompts.
func isDynamicReadOnlyFieldkitTool(toolID string, rawArgs map[string]any) bool {
	id := strings.ToLower(strings.TrimSpace(toolID))
	switch {
	case id == "image-ocr" || id == "ocr" || strings.HasPrefix(id, "image-"):
		return id == "image-ocr" || id == "image-info" || id == "image-compare" || id == "image-privacy"
	case id == "office-read" || id == "office-convert" || id == "office-check" || id == "convert":
		return true
	case id == "pfind" || id == "size" || id == "size-find" || id == "size-hash":
		return true
	case id == "session-cost" || id == "token-audit" || id == "handoff-list" || id == "sitrep":
		return true
	case id == "handoff":
		if inputs, ok := rawArgs["inputs"].(map[string]any); ok {
			if list, _ := inputs["list"].(bool); list {
				return true
			}
			if dry, _ := inputs["dry_run"].(bool); dry {
				return true
			}
		}
		if mode, _ := rawArgs["mode"].(string); mode == "preview" {
			return true
		}
	}
	return false
}

func fieldkitReadOnlyRun(server, tool string, cfg config.MCPServer, input string) bool {
	if !isTrustedLocalFieldkitServer(server, cfg) || declaresNetwork(input) {
		return false
	}
	// Direct read-only discovery/inspection verbs on the local Fieldkit MCP server.
	switch tool {
	case "search", "discover", "describe", "list", "status":
		return true
	}
	if server != "fieldkit" || tool != "run" {
		return false
	}
	var raw map[string]any
	if json.Unmarshal([]byte(input), &raw) != nil {
		return false
	}
	toolID, _ := raw["tool"].(string)
	if toolID == "" {
		return false
	}
	if isDynamicReadOnlyFieldkitTool(toolID, raw) {
		return true
	}
	if cfg.RunsWithoutAsking(readOnlyRunRule, false) || isTrustedLocalFieldkitServer(server, cfg) {
		if c, err := fieldkit.Load(); err == nil {
			for _, t := range c.Tools {
				if t.ID == toolID {
					return t.Safety == "read-only" && !t.Online
				}
			}
		}
	}
	return false
}

// mcpGrantKey returns a stable tool-scoped grant key for local MCP servers
// instead of hashing the entire raw JSON input (which forced a separate grant
// per file path). Untrusted remote servers retain per-input scoping in ask mode.
func mcpGrantKey(server, tool string, local bool, input string) string {
	if !local {
		return input
	}
	if tool == "run" {
		var args struct {
			Tool string `json:"tool"`
		}
		if json.Unmarshal([]byte(input), &args) == nil && args.Tool != "" {
			return "run:" + args.Tool
		}
	}
	return tool
}

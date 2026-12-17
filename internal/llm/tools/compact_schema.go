package tools

import (
	"fmt"
	"sort"
	"strings"
)

// GORILLA OVERRIDE (Order 17 Part 4): deterministic TSCG-inspired compact
// schemas (variant C) for benchmark evaluation.
//
// Provider compatibility finding:
//   - Every native tool-calling provider (OpenAI, ChatGPT Responses API,
//     Anthropic, Gemini, Antigravity, OpenRouter, local llama.cpp OpenAI API)
//     requires a valid JSON Schema object in the wire `tools` array. Replacing
//     the JSON `tools` array with plain TSCG text breaks native tool calling
//     and would require a second tool-call parser.
//   - Therefore, variant C preserves the native JSON Schema envelope
//     (name, type:"object", property names, types, enum, items, required) so
//     native tool calls work unchanged on every provider, while compiling away
//     redundant per-property `description` strings into a single deterministic,
//     key-sorted compact signature line. Same input always yields identical
//     bytes for prompt-cache stability.

type compactSchemaTool struct {
	BaseTool
}

func (t compactSchemaTool) Info() ToolInfo {
	info := t.BaseTool.Info()
	if len(info.Parameters) == 0 {
		return info
	}
	reqSet := make(map[string]bool, len(info.Required))
	for _, r := range info.Required {
		reqSet[r] = true
	}

	keys := make([]string, 0, len(info.Parameters))
	for k := range info.Parameters {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	compactProps := make(map[string]any, len(info.Parameters))
	sigParts := make([]string, 0, len(keys))
	for _, k := range keys {
		raw := info.Parameters[k]
		propMap, ok := raw.(map[string]any)
		if !ok {
			compactProps[k] = raw
			sigParts = append(sigParts, k)
			continue
		}
		// Copy structural schema keys only (drop verbose per-property description).
		clean := make(map[string]any, len(propMap))
		for pk, pv := range propMap {
			if pk == "description" {
				continue
			}
			clean[pk] = pv
		}
		compactProps[k] = clean

		typ := "any"
		if s, ok := propMap["type"].(string); ok && s != "" {
			typ = s
		}
		marker := ""
		if reqSet[k] {
			marker = "!"
		}
		sigParts = append(sigParts, fmt.Sprintf("%s%s:%s", k, marker, typ))
	}

	info.Parameters = compactProps
	if len(sigParts) > 0 {
		sig := "Args: " + strings.Join(sigParts, ", ")
		if info.Description != "" {
			info.Description = info.Description + "\n" + sig
		} else {
			info.Description = sig
		}
	}
	return info
}

// WithCompactSchemas applies brief descriptions first, then strips redundant
// per-property JSON descriptions into a deterministic sorted signature while
// keeping the native JSON schema valid for all providers.
func WithCompactSchemas(all []BaseTool) []BaseTool {
	brief := WithBriefDescriptions(all)
	out := make([]BaseTool, len(brief))
	for i, t := range brief {
		out[i] = compactSchemaTool{t}
	}
	return out
}

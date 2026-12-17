package tools

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOrder17_Part4_CompactSchemasDeterministicAndSmaller(t *testing.T) {
	all := []BaseTool{
		NewBashTool(nil),
		NewFindTool(),
		NewEditTool(nil, nil, nil),
		NewViewTool(nil),
		NewWriteTool(nil, nil, nil),
		NewPatchTool(nil, nil, nil),
		NewFilesTool(nil),
	}
	ts := NewToolSearchTool(func() []BaseTool { return all })
	all = append(all, ts)

	c1 := WithCompactSchemas(all)
	c2 := WithCompactSchemas(all)

	fullBytes, compactBytes := 0, 0
	for i := range all {
		fJSON, err := json.Marshal(all[i].Info())
		if err != nil {
			t.Fatalf("marshal full %s: %v", all[i].Info().Name, err)
		}
		c1JSON, err := json.Marshal(c1[i].Info())
		if err != nil {
			t.Fatalf("marshal compact1 %s: %v", c1[i].Info().Name, err)
		}
		c2JSON, err := json.Marshal(c2[i].Info())
		if err != nil {
			t.Fatalf("marshal compact2 %s: %v", c2[i].Info().Name, err)
		}
		if string(c1JSON) != string(c2JSON) {
			t.Fatalf("tool %s: WithCompactSchemas is not deterministic", all[i].Info().Name)
		}
		fullBytes += len(fJSON)
		compactBytes += len(c1JSON)

		// Native schema properties and required fields must remain intact.
		fInfo := all[i].Info()
		cInfo := c1[i].Info()
		if len(cInfo.Parameters) != len(fInfo.Parameters) {
			t.Errorf("tool %s: parameter count changed %d -> %d", fInfo.Name, len(fInfo.Parameters), len(cInfo.Parameters))
		}
		if len(cInfo.Required) != len(fInfo.Required) {
			t.Errorf("tool %s: required count changed %d -> %d", fInfo.Name, len(fInfo.Required), len(cInfo.Required))
		}
		if !strings.Contains(cInfo.Description, "Args:") {
			t.Errorf("tool %s: compact description missing Args signature", fInfo.Name)
		}
		t.Logf("%-12s full=%4d B -> compact=%4d B", fInfo.Name, len(fJSON), len(c1JSON))
	}

	if compactBytes >= fullBytes {
		t.Fatalf("compact schemas (%d B) did not shrink full schemas (%d B)", compactBytes, fullBytes)
	}
	t.Logf("TOTAL: %d B -> %d B (saved %.1f%%)", fullBytes, compactBytes, float64(fullBytes-compactBytes)/float64(fullBytes)*100)
}

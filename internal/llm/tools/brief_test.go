package tools

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestOrder17_Part3_BriefDescriptionsShortenAndPreserveSchema(t *testing.T) {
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

	brief := WithBriefDescriptions(all)
	if len(brief) != len(all) {
		t.Fatalf("len(brief)=%d != len(all)=%d", len(brief), len(all))
	}

	fullChars, briefChars := 0, 0
	for i := range all {
		fInfo := all[i].Info()
		bInfo := brief[i].Info()
		if fInfo.Name != bInfo.Name {
			t.Fatalf("tool %d name changed: %q -> %q", i, fInfo.Name, bInfo.Name)
		}
		if !reflect.DeepEqual(fInfo.Parameters, bInfo.Parameters) {
			t.Errorf("tool %s: Parameters changed under WithBriefDescriptions", fInfo.Name)
		}
		if !reflect.DeepEqual(fInfo.Required, bInfo.Required) {
			t.Errorf("tool %s: Required changed under WithBriefDescriptions", fInfo.Name)
		}
		if len(bInfo.Description) >= len(fInfo.Description) && fInfo.Name != FilesToolName {
			t.Errorf("tool %s: brief description (%d chars) is not shorter than full (%d chars)",
				fInfo.Name, len(bInfo.Description), len(fInfo.Description))
		}
		fullChars += len(fInfo.Description)
		briefChars += len(bInfo.Description)
		t.Logf("%-12s full=%4d chars -> brief=%4d chars", fInfo.Name, len(fInfo.Description), len(bInfo.Description))
	}
	t.Logf("TOTAL descriptions: %d -> %d chars (saved %d chars)", fullChars, briefChars, fullChars-briefChars)

	// Critical rules must survive shortening.
	byName := map[string]string{}
	for _, tl := range brief {
		byName[tl.Info().Name] = tl.Info().Description
	}
	checks := map[string][]string{
		EditToolName:       {"EXACTLY", "unique", "absolute"},
		ViewToolName:       {"OCR", "2000"},
		WriteToolName:      {"Read existing files", "view"},
		PatchToolName:      {"*** Begin Patch", "*** End Patch", "absolute"},
		FilesToolName:      {"Recycle Bin", "robocopy"},
		FindToolName:       {"TRUNCATED"},
		ToolSearchToolName: {"help:<name>", "select:<name>"},
	}
	for name, wants := range checks {
		desc := byName[name]
		for _, w := range wants {
			if !strings.Contains(desc, w) {
				t.Errorf("brief description for %s missing critical guidance %q", name, w)
			}
		}
	}
}

func TestOrder17_Part3_ToolSearchHelpReturnsFullDocumentation(t *testing.T) {
	edit := NewEditTool(nil, nil, nil)
	ts := NewToolSearchTool(func() []BaseTool { return []BaseTool{edit} })

	resp, err := ts.Run(context.Background(), ToolCall{
		ID:    "c1",
		Name:  ToolSearchToolName,
		Input: `{"query":"help:edit"}`,
	})
	if err != nil {
		t.Fatalf("tool_search help:edit error: %v", err)
	}
	if resp.IsError {
		t.Fatalf("tool_search help:edit returned error response: %s", resp.Content)
	}
	if !strings.Contains(resp.Content, edit.Info().Description) {
		t.Errorf("help:edit response did not include full edit description")
	}
}

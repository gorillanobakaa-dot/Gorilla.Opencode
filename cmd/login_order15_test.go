package cmd

import "testing"

func TestOrder15d_ChatGPTModelSlugsFiltersHidden(t *testing.T) {
	body := `{"models":[
		{"slug":"gpt-6-luna","visibility":"list"},
		{"slug":"gpt-5.6-luna","visibility":"list"},
		{"slug":"gpt-hidden-1","visibility":"hide"},
		{"slug":"gpt-hidden-2","visibility":"hide"},
		{"slug":"gpt-hidden-3","visibility":"hide"}
	]}`
	visible, hidden, ok := chatgptModelSlugs(body)
	if !ok {
		t.Fatal("expected ok=true")
	}
	if len(visible) != 2 {
		t.Errorf("visible = %v (len %d), want 2", visible, len(visible))
	}
	if len(hidden) != 3 {
		t.Errorf("hidden = %v (len %d), want 3", hidden, len(hidden))
	}
}

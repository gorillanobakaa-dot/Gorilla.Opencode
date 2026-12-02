package models

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRefreshLoadedWindow(t *testing.T) {
	loaded := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"data":[{"id":"window-test","object":"model","type":"llm","loaded_context_length":%d}]}`, loaded)
	}))
	defer srv.Close()

	id := ModelID("local.window-test")
	SupportedModels[id] = Model{ID: id, APIModel: "window-test", Provider: ProviderLocal, ContextWindow: 32768, DefaultMaxTokens: 8192}
	RegisterLocalRouteForTest(id, srv.URL+"/v1", "")
	defer func() {
		delete(SupportedModels, id)
		ClearLocalRouteForTest(id)
	}()

	if _, changed := RefreshLoadedWindow(id); changed {
		t.Fatal("an unloaded model (length 0) must change nothing")
	}
	loaded = 12000
	m, changed := RefreshLoadedWindow(id)
	if !changed || m.ContextWindow != 12000 || m.DefaultMaxTokens != 6000 {
		t.Fatalf("changed=%v window=%d max=%d", changed, m.ContextWindow, m.DefaultMaxTokens)
	}
	if SupportedModels[id].ContextWindow != 12000 {
		t.Fatal("the new window was not recorded")
	}
	if _, changed := RefreshLoadedWindow(id); changed {
		t.Fatal("the same figure again is not a change")
	}
	if onOwnNetwork("https://integrate.api.nvidia.com/v1") {
		t.Fatal("a hosted gateway must not be asked every turn")
	}
}

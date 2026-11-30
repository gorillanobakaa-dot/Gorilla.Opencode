package models

import (
	"cmp"
	"net"
	"net/http"
	"net/url"
	"time"
)

// GORILLA FIX: a local model's window was read only at launch and when the model
// picker opened. LM Studio loads a model on demand at its own saved setting, or
// reloads it smaller in another window, so the context preflight kept judging
// requests against a window that no longer existed. The agent now asks again at
// the start of each turn.

// RefreshLoadedWindow re-reads the window the runtime has actually loaded for id
// and records it. It reports true when the figure changed.
//
// It only reads; it never loads or unloads. Only a server on this machine or on
// a private address is asked, so a hosted gateway gets no extra request. A model
// that is not loaded, or a runtime that reports no loaded length, changes
// nothing.
func RefreshLoadedWindow(id ModelID) (Model, bool) {
	route, routed := localRoute[id]
	model, known := SupportedModels[id]
	if !routed || !known || !onOwnNetwork(route.BaseURL) {
		return model, false
	}
	u, err := url.Parse(route.BaseURL)
	if err != nil {
		return model, false
	}
	u.Path = lmStudioBetaModelsPath
	client := &http.Client{Timeout: 2 * time.Second, Transport: localHTTP.Transport}

	var loaded int64
	for _, m := range listLocalModelsWith(client, u.String(), route.APIKey) {
		if m.ID == model.APIModel {
			loaded = cmp.Or(m.LoadedContextLength, loaded)
		}
	}
	if loaded <= 0 || loaded == model.ContextWindow {
		return model, false
	}

	// After the listing, never across it: see registry_edit.go.
	SupportedModels, _, commit := beginRegistryEdit()
	defer commit()
	model, known = SupportedModels[id]
	if !known {
		return model, false
	}
	model.ContextWindow = loaded
	model.DefaultMaxTokens = min(loaded/2, 8192)
	SupportedModels[id] = model
	return model, true
}

// onOwnNetwork reports whether baseURL is loopback or a private address.
func onOwnNetwork(baseURL string) bool {
	if isLoopback(baseURL) {
		return true
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	return ip != nil && ip.IsPrivate()
}

package lsp

import (
	"encoding/json"
	"testing"
)

func TestAPanickingNotificationHandlerDoesNotEndTheProgram(t *testing.T) {
	runNotificationHandler("x/boom", func(json.RawMessage) { panic("boom") }, nil)
	ran := false
	runNotificationHandler("x/ok", func(json.RawMessage) { ran = true }, nil)
	if !ran {
		t.Fatal("the next handler did not run")
	}
}

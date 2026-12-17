package acp

import "testing"

func TestAPanickingHandlerIsAnsweredNotFatal(t *testing.T) {
	var code int
	guardDispatch("session/prompt", false, func(c int, _ string) { code = c }, func() { panic("boom") })
	if code != codeInternal {
		t.Fatalf("want an internal error answer, got %d", code)
	}
	code = 0
	guardDispatch("note", true, func(c int, _ string) { code = c }, func() { panic("boom") })
	if code != 0 {
		t.Fatalf("a notification must not be answered, got %d", code)
	}
}

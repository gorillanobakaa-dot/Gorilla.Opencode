package agent

import "testing"

// Plan G7.2: stop is understood beyond English and Romanian, and only as a
// whole message.
func TestStopWordsInMoreLanguages(t *testing.T) {
	for _, s := range []string{"Stop!", "para", "Arrête.", "Stopp", "basta", "стоп", "停止", "توقف"} {
		if !IsStopWord(s) {
			t.Errorf("%q is not understood as stop", s)
		}
	}
	for _, s := range []string{"para que sirve esto", "do not stop", "add a stop button"} {
		if IsStopWord(s) {
			t.Errorf("%q was taken as stop", s)
		}
	}
}

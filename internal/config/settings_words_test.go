package config

import (
	"strings"
	"testing"
)

// Every hand-written /settings row reads in each language, and English stays
// exactly what the code says. The extras-* rows are built from the shared
// extras wording and are not here yet.
func TestSettingsRowsReadInEveryLanguage(t *testing.T) {
	for _, lang := range []string{"es", "it", "pt", "ro"} {
		t.Setenv("FIELDKIT_LANG", lang)
		for _, s := range Settings {
			if strings.HasPrefix(s.ID, "extras-") {
				continue
			}
			if s.NameT() == s.Name {
				t.Errorf("%s %s: name still English", lang, s.ID)
			}
			if s.LaymanT() == s.Layman {
				t.Errorf("%s %s: layman still English", lang, s.ID)
			}
			if s.Kind == KindBool && (s.WhenOnT() == s.WhenOn || s.WhenOffT() == s.WhenOff) {
				t.Errorf("%s %s: on/off still English", lang, s.ID)
			}
			if s.ReadOnly && s.ReadOnlyWhyT() == s.ReadOnlyWhy {
				t.Errorf("%s %s: read-only reason still English", lang, s.ID)
			}
		}
	}
	t.Setenv("FIELDKIT_LANG", "en")
	for _, s := range Settings {
		if s.NameT() != s.Name || s.LaymanT() != s.Layman {
			t.Errorf("en %s changed", s.ID)
		}
	}
}

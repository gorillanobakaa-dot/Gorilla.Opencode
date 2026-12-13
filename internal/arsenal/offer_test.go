package arsenal

import "testing"

// G6.2: "never" is remembered; the first-run offer is asked once.
func TestNeverAndFirstRunOffer(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	if Never("x") {
		t.Fatal("nothing answered yet")
	}
	if err := SetNever("x"); err != nil {
		t.Fatal(err)
	}
	if !Never("x") {
		t.Fatal("never was forgotten")
	}
	none := func(Manifest) (PackageManager, map[string]Status) { return APT, map[string]Status{} }
	first, ok := FirstRunOffer(none)
	if !ok || first.ID == "" || len(first.Commands) == 0 {
		t.Fatalf("no first-run offer: %+v", first)
	}
	if _, again := FirstRunOffer(none); again {
		t.Fatal("first-run offer asked twice")
	}
}

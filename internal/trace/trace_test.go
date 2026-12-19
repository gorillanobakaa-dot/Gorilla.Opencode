package trace

import "testing"

func TestEventsKeepOrderAndSessions(t *testing.T) {
	Reset()
	defer Reset()
	App("", "start_model", "x")
	Add("s1", KindHook, map[string]any{"name": "h"})
	Add("s2", KindHook, map[string]any{"name": "other"})
	got := Events("s1")
	if len(got) != 2 || got[0].Kind != KindApp || got[1].Data["name"] != "h" || got[0].Seq >= got[1].Seq {
		t.Fatalf("got %+v", got)
	}
}

func TestOldestEventsDropAndAreCounted(t *testing.T) {
	Reset()
	defer Reset()
	for i := 0; i < maxEvents+7; i++ {
		Add("s", KindApp, nil)
	}
	if Lost() != 7 || len(Events("s")) != maxEvents {
		t.Fatalf("lost %d kept %d", Lost(), len(Events("s")))
	}
}

func TestHeaderKeepsKnownFields(t *testing.T) {
	Reset()
	defer Reset()
	SetHeader(Header{Version: "1", OS: "linux"})
	SetHeader(Header{StartModel: "m"})
	h := GetHeader()
	if h.Version != "1" || h.OS != "linux" || h.StartModel != "m" {
		t.Fatalf("%+v", h)
	}
}

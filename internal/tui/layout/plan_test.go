package layout

import "testing"

func TestPlanNeverOverlapsAnywhere(t *testing.T) {
	for w := 1; w <= 300; w += 7 {
		for h := 1; h <= 80; h++ {
			p := NewPlan(w, h)
			for _, r := range []Rect{p.Notice, p.Dialog, p.Status} {
				if r.W > 0 && !r.Inside(p.Screen) {
					t.Fatalf("%dx%d: %+v outside the screen", w, h, r)
				}
			}
			if p.Notice.Overlaps(p.Dialog) || p.Status.Overlaps(p.Dialog) || p.Notice.Overlaps(p.Status) {
				t.Fatalf("%dx%d: widgets share a row: %+v", w, h, p)
			}
			d := p.PlaceDialog(500, 500)
			if d.W > 0 && d.H > 0 && !d.Inside(p.Dialog) {
				t.Fatalf("%dx%d: dialog %+v outside its area %+v", w, h, d, p.Dialog)
			}
		}
	}
}

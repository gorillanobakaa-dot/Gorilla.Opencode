package layout

// Rect is a block of terminal cells: X,Y is the top-left cell.
type Rect struct{ X, Y, W, H int }

// Bottom is the first row under the rectangle.
func (r Rect) Bottom() int { return r.Y + r.H }

// Right is the first column right of the rectangle.
func (r Rect) Right() int { return r.X + r.W }

// Overlaps reports whether the two rectangles share a cell.
func (r Rect) Overlaps(o Rect) bool {
	return r.W > 0 && r.H > 0 && o.W > 0 && o.H > 0 &&
		r.X < o.Right() && o.X < r.Right() && r.Y < o.Bottom() && o.Y < r.Bottom()
}

// Inside reports whether r lies wholly within o.
func (r Rect) Inside(o Rect) bool {
	return r.X >= o.X && r.Y >= o.Y && r.Right() <= o.Right() && r.Bottom() <= o.Bottom()
}

// Plan is the one answer to "where does each widget go". Every widget takes its
// rectangle from here; none computes its own position (P54).
type Plan struct {
	Screen Rect // the whole terminal
	Notice Rect // the notification row: its own row, never covered
	Dialog Rect // where a dialog may be drawn: below the notice, inside the screen
	Status Rect // the status bar row (last row of the screen)
}

// NewPlan lays out a w x h terminal. The notice gets row 0 whenever the screen
// has room for it (h >= 4), the status bar gets the last row, and the dialog
// area is what is left between them.
func NewPlan(w, h int) Plan {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	p := Plan{Screen: Rect{0, 0, w, h}}
	top := 0
	if h >= 4 {
		p.Notice = Rect{0, 0, w, 1}
		top = 1
	}
	bottom := h
	if h >= 2 {
		p.Status = Rect{0, h - 1, w, 1}
		bottom = h - 1
	}
	p.Dialog = Rect{0, top, w, bottom - top}
	return p
}

// PlaceDialog returns the rectangle for a dialog of size dw x dh: centred
// horizontally and vertically in the dialog area, shrunk to fit it.
func (p Plan) PlaceDialog(dw, dh int) Rect {
	if dw > p.Dialog.W {
		dw = p.Dialog.W
	}
	if dh > p.Dialog.H {
		dh = p.Dialog.H
	}
	if dw < 0 {
		dw = 0
	}
	if dh < 0 {
		dh = 0
	}
	return Rect{
		X: p.Dialog.X + (p.Dialog.W-dw)/2,
		Y: p.Dialog.Y + (p.Dialog.H-dh)/2,
		W: dw, H: dh,
	}
}

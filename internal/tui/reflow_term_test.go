package tui

import (
	"strings"
	"sync"
)

// reflowTerm is a small terminal model that REWRAPS on resize, the way Windows
// Terminal, macOS Terminal and VTE do. The grid emulator in tui/inline does not,
// and a resize is exactly where printed lines were lost (P54).
//
// Rows are kept in one list (history and screen together). A row with cont set
// continues the row above it (it is the wrapped part of one logical line).
type reflowTerm struct {
	mu      sync.Mutex
	w, h    int
	rows    []*rtRow
	top     int // index of the first screen row
	cy, cx  int // cursor, cy absolute
	pending bool
}

type rtRow struct {
	text []rune
	cont bool
}

func newReflowTerm(w, h int) *reflowTerm {
	t := &reflowTerm{w: w, h: h}
	t.rows = []*rtRow{{}}
	return t
}

func (t *reflowTerm) row() *rtRow {
	for t.cy >= len(t.rows) {
		t.rows = append(t.rows, &rtRow{})
	}
	return t.rows[t.cy]
}

func (t *reflowTerm) fixTop() {
	if t.cy >= t.top+t.h {
		t.top = t.cy - t.h + 1
	}
}

func (t *reflowTerm) lineFeed() {
	t.cy++
	t.row()
	t.fixTop()
}

func (t *reflowTerm) put(r rune) {
	if t.pending {
		t.cy++
		t.row().cont = true
		t.cx = 0
		t.pending = false
		t.fixTop()
	}
	rw := t.row()
	for len(rw.text) < t.cx {
		rw.text = append(rw.text, ' ')
	}
	if t.cx < len(rw.text) {
		rw.text[t.cx] = r
	} else {
		rw.text = append(rw.text, r)
	}
	t.cx++
	if t.cx >= t.w {
		t.cx = t.w - 1
		t.pending = true
	}
}

// Write feeds terminal output. Only what bubbletea's inline renderer emits.
func (t *reflowTerm) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	rs := []rune(string(p))
	for i := 0; i < len(rs); i++ {
		switch r := rs[i]; r {
		case '\r':
			t.cx, t.pending = 0, false
		case '\n':
			t.pending = false
			t.lineFeed()
		case 0x1b:
			if i+1 < len(rs) && rs[i+1] == '[' {
				j := i + 2
				for j < len(rs) && (rs[j] < 0x40 || rs[j] > 0x7e) {
					j++
				}
				if j < len(rs) {
					t.csi(string(rs[i+2:j]), rs[j])
				}
				i = j
			} else if i+1 < len(rs) {
				i++
			}
		default:
			if r >= 0x20 {
				t.put(r)
			}
		}
	}
	return len(p), nil
}

func atoi(s string, def int) int {
	if s == "" || strings.HasPrefix(s, "?") {
		return def
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return def
		}
		n = n*10 + int(c-'0')
	}
	if n == 0 {
		return def
	}
	return n
}

func (t *reflowTerm) csi(params string, final rune) {
	switch final {
	case 'A':
		t.cy -= atoi(params, 1)
		if t.cy < t.top {
			t.cy = t.top // the cursor cannot enter the scrollback
		}
		t.pending = false
	case 'B':
		t.cy += atoi(params, 1)
		t.row()
		t.fixTop()
	case 'D':
		t.cx -= atoi(params, 1)
		if t.cx < 0 {
			t.cx = 0
		}
		t.pending = false
	case 'K':
		rw := t.row()
		switch params {
		case "", "0":
			if t.cx < len(rw.text) {
				rw.text = rw.text[:t.cx]
			}
		case "2":
			rw.text = nil
		}
	case 'J':
		rw := t.row()
		if params == "" || params == "0" {
			if t.cx < len(rw.text) {
				rw.text = rw.text[:t.cx]
			}
			if t.cy+1 < len(t.rows) {
				t.rows = t.rows[:t.cy+1]
			}
		}
	}
}

// Resize rewraps every logical line to the new size, keeping the cursor on the
// same character.
func (t *reflowTerm) Resize(w, h int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	type logical struct{ text []rune }
	var lines []logical
	curLine, curOff := 0, 0
	for i, rw := range t.rows {
		if i == 0 || !rw.cont {
			lines = append(lines, logical{})
		}
		if i == t.cy {
			curLine = len(lines) - 1
			curOff = len(lines[curLine].text) + t.cx
		}
		lines[len(lines)-1].text = append(lines[len(lines)-1].text, rw.text...)
		if len(rw.text) < t.w && i+1 < len(t.rows) && t.rows[i+1].cont {
			// a short row followed by a continuation: pad (cannot happen with
			// autowrap, kept so a model bug shows up as spaces, not lost text)
			for len(lines[len(lines)-1].text)%t.w != 0 {
				lines[len(lines)-1].text = append(lines[len(lines)-1].text, ' ')
			}
		}
	}
	t.w, t.h = w, h
	t.rows = nil
	for li, ln := range lines {
		txt := ln.text
		if li != curLine {
			txt = []rune(strings.TrimRight(string(txt), " "))
		} else {
			for len(txt) < curOff+1 {
				txt = append(txt, ' ')
			}
		}
		before := len(t.rows)
		first := true
		for {
			n := len(txt)
			if n > w {
				n = w
			}
			t.rows = append(t.rows, &rtRow{text: append([]rune(nil), txt[:n]...), cont: !first})
			first = false
			txt = txt[n:]
			if len(txt) == 0 {
				break
			}
		}
		if li == curLine {
			t.cy = before + curOff/w
			t.cx = curOff % w
		}
	}
	t.pending = false
	if t.cy >= len(t.rows) {
		t.cy = len(t.rows) - 1
	}
	t.top = len(t.rows) - h
	if t.top < 0 {
		t.top = 0
	}
	if t.cy < t.top {
		t.top = t.cy
	}
}

// Logical returns every logical line, wrapped rows joined, trailing spaces cut.
func (t *reflowTerm) Logical() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []string
	for i, rw := range t.rows {
		if i == 0 || !rw.cont {
			out = append(out, "")
		}
		out[len(out)-1] += string(rw.text)
	}
	for i := range out {
		out[i] = strings.TrimRight(out[i], " ")
	}
	return out
}

// Count reports how many times text appears in all the terminal holds.
func (t *reflowTerm) Count(text string) int {
	return strings.Count(strings.Join(t.Logical(), "\n"), text)
}

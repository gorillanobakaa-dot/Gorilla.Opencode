package chat

import (
	"fmt"
	"time"
)

// liveMeter is the status-bar counter shown while the model works: thinking
// tokens, answer tokens and the current rate, refreshed about once a second.
// Before the first word it shows only the time so far, in calm words: slow is
// not stuck, so it never says "stuck".
//
// Counts are estimates from received characters (about four per token) until
// the provider reports real usage on the finished answer.
type liveMeter struct {
	start     time.Time // when the wait began
	firstAt   time.Time // when the first character arrived
	shownAt   time.Time // when the text was last refreshed
	think     int       // estimated thinking tokens, as last shown
	answer    int       // estimated answer tokens, as last shown
	rate      float64
	text      string
	lastChars int
}

const meterRefresh = time.Second

func estTokens(chars int) int { return (chars + 3) / 4 }

// Reset forgets the previous turn.
func (l *liveMeter) Reset() { *l = liveMeter{} }

// Observe feeds the characters received so far and returns the text to show.
func (l *liveMeter) Observe(now time.Time, thinkChars, answerChars int) string {
	if l.start.IsZero() {
		l.start = now
	}
	total := thinkChars + answerChars
	if total == 0 {
		// Waiting for the first word: elapsed time only.
		if now.Sub(l.shownAt) >= meterRefresh || l.text == "" {
			l.shownAt = now
			l.text = fmt.Sprintf("waiting for first word, %s so far", meterDur(now.Sub(l.start)))
		}
		return l.text
	}
	if l.firstAt.IsZero() {
		l.firstAt = now
		l.shownAt = time.Time{}
	}
	if now.Sub(l.shownAt) >= meterRefresh {
		l.shownAt = now
		l.think = estTokens(thinkChars)
		l.answer = estTokens(answerChars)
		if d := now.Sub(l.firstAt).Seconds(); d >= 1 {
			l.rate = float64(estTokens(total)) / d
		}
		l.text = l.format()
	}
	return l.text
}

func (l *liveMeter) format() string {
	s := fmt.Sprintf("~%d thinking, ~%d answer", l.think, l.answer)
	if l.rate > 0 {
		s += fmt.Sprintf(", ~%.1f tok/s", l.rate)
	}
	return s
}

func meterDur(d time.Duration) string {
	s := int(d.Seconds())
	if s < 60 {
		return fmt.Sprintf("%ds", s)
	}
	return fmt.Sprintf("%dm%02ds", s/60, s%60)
}

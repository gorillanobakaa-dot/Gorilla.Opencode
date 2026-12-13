package chat

import (
	"fmt"
	"time"

	"github.com/opencode-ai/opencode/internal/llm/provider"
	"github.com/opencode-ai/opencode/internal/message"
)

// liveMeter is the status-bar counter shown while the model works: thinking
// tokens, answer tokens and the current rate, refreshed about once a second.
// Before the first word it shows only the time so far, in calm words: slow is
// not stuck, so it never says "stuck".
//
// The figures come from what the endpoint streams (provider.CurrentProgress):
// prompt tokens read out of the total, tokens generated and the speed. Where an
// endpoint reports nothing the count is an estimate, marked "~": received
// characters (about four per token) or the size of the request.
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
	return l.ObserveWith(now, thinkChars, answerChars, provider.Progress{})
}

// ObserveWith is Observe plus the endpoint's own progress reading.
func (l *liveMeter) ObserveWith(now time.Time, thinkChars, answerChars int, snap provider.Progress) string {
	if l.start.IsZero() {
		l.start = now
	}
	total := thinkChars + answerChars
	if total == 0 {
		// Waiting for the first word: elapsed time only.
		if now.Sub(l.shownAt) >= meterRefresh || l.text == "" {
			l.shownAt = now
			l.text = waitText(snap, now.Sub(l.start))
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
		if snap.Active && snap.Generated > 0 {
			l.text = streamText(snap, l.rate)
		}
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

// waitText is the status while no word has arrived: how far the model has read
// the prompt when the endpoint says, else a marked estimate of the prompt size,
// else only the time.
func waitText(snap provider.Progress, waited time.Duration) string {
	d := meterDur(waited)
	switch {
	case snap.Active && snap.PromptExact && snap.PromptTotal > 0 && snap.PromptDone >= 0:
		return fmt.Sprintf("reading prompt %d/%d (%d%%), %s", snap.PromptDone, snap.PromptTotal,
			snap.PromptDone*100/snap.PromptTotal, d)
	case snap.Active && snap.PromptTotal > 0:
		return fmt.Sprintf("reading prompt ~%d tokens, %s so far", snap.PromptTotal, d)
	}
	return fmt.Sprintf("waiting for first word, %s so far", d)
}

// meterLine is the second bottom line. While a request runs: how long the
// prompt has been read, its size, the speed and the time left, then the writing
// speed. Between requests: the last measured values. "~" marks an estimate.
func meterLine(running bool, live string, waiting bool, snap provider.Progress, waited time.Duration, last message.Speed) string {
	if !running {
		return lastLine(last)
	}
	if !waiting {
		return live
	}
	// Reading speed: from this request's own progress, else from the last one.
	rate, mark := 0.0, "~"
	if snap.PromptExact && snap.PromptDone > 0 && waited >= time.Second {
		rate, mark = float64(snap.PromptDone)/waited.Seconds(), ""
	} else if last.FirstMS >= 1000 && last.PromptTokens > 0 {
		rate = float64(last.PromptTokens) / (float64(last.FirstMS) / 1000)
	}
	if rate <= 0 || snap.PromptTotal <= 0 {
		return live
	}
	left := float64(snap.PromptTotal) - rate*waited.Seconds()
	if snap.PromptExact && snap.PromptDone >= 0 {
		left = float64(snap.PromptTotal - snap.PromptDone)
	}
	line := fmt.Sprintf("%s | %s%.0f tok/s", live, mark, rate)
	if left > 0 {
		line += " | ETA " + mark + meterDur(time.Duration(left/rate*float64(time.Second)))
	}
	return line
}

// lastLine keeps the last measured call on screen.
func lastLine(s message.Speed) string {
	if s.FirstMS <= 0 {
		return ""
	}
	line := "last answer: read " + meterDur(time.Duration(s.FirstMS)*time.Millisecond)
	if s.PromptTokens > 0 {
		line += fmt.Sprintf(" (%d tokens", s.PromptTokens)
		if s.FirstMS >= 1000 {
			line += fmt.Sprintf(", ~%.0f tok/s", float64(s.PromptTokens)/(float64(s.FirstMS)/1000))
		}
		line += ")"
	}
	if s.OutputTokens > 0 {
		line += " | write "
		if r := s.TokensPerSecond(); r > 0 {
			line += fmt.Sprintf("%.1f tok/s ", r)
		}
		line += fmt.Sprintf("(%d tokens)", s.OutputTokens)
	}
	return line
}

// streamText is the status while words arrive, from the endpoint's reading.
func streamText(snap provider.Progress, fallbackRate float64) string {
	mark := "~"
	if snap.GenExact {
		mark = ""
	}
	rate := snap.TokPerSec
	if rate <= 0 {
		rate = fallbackRate
	}
	s := ""
	if snap.PromptTotal > 0 {
		pm := "~"
		if snap.PromptExact {
			pm = ""
		}
		s = fmt.Sprintf("prompt %s%d, ", pm, snap.PromptTotal)
	}
	s += fmt.Sprintf("%s%d tokens", mark, snap.Generated)
	if rate > 0 {
		s += fmt.Sprintf(", %s%.1f tok/s", mark, rate)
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

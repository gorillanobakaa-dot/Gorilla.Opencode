package tools

import (
	"regexp"
	"strings"
)

// F15: with no source given, web_search defaults to the scholarly index. A
// question about now (the weather, a price, a score, today's news) is not in a
// scholarly index; the model got papers about weather and no answer.
//
// liveQuestion is deliberately narrow: words that only mean "the live world".
// A model that wants scholarship still gets it by default or by naming
// source=scholar, and one that names a source is never second-guessed.
var liveQuestion = regexp.MustCompile(`(?i)\b(weather|forecast|temperature|rain(?:ing)?|humidity|stock price|share price|exchange rate|score|scores|standings|news|headlines|live|tonight|tomorrow|right now|currently|today'?s?|this week)\b`)

// defaultSearchSource is the source used when the model gave none. webOK says
// a web route is configured; without one a live question falls back to the
// scholarly default instead of a refusal the model did not ask for.
func defaultSearchSource(query string, webOK bool) string {
	if webOK && liveQuestion.MatchString(strings.TrimSpace(query)) {
		return "web"
	}
	return "scholar"
}

func webRouteAvailable() bool {
	return searxngEndpoint() != "" || lynxPath() != "" || builtinReaderEnabled()
}

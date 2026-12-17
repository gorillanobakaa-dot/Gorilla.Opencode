package tools

// defaultSearchSource is the source used when the model gave none: the open web
// when this machine can reach it. It was the scholarly index, so a plain search
// for an error message or the weather came back as papers. A model that wants
// papers names source=scholar, and one that names a source is never
// second-guessed.
func defaultSearchSource(webOK bool) string {
	if webOK {
		return "web"
	}
	return "scholar"
}

// webRouteAvailable reports whether source: web can be searched here at all.
func webRouteAvailable() bool {
	return searxngEndpoint() != "" || gorillaWebPath() != "" || lynxPath() != "" || builtinReaderEnabled() || fieldkitFound()
}

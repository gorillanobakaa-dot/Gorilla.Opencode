package config

// DefaultAutoCompactMaxTokens is the default fixed token cap for automatic
// conversation compaction (Stage B2.3). The effective trigger is the lower of
// 85% of the model's usable window and this cap.
const DefaultAutoCompactMaxTokens int64 = 150000

// AutoCompactLimit returns the effective token threshold at which automatic
// compaction runs for a model with the given usable context window.
func AutoCompactLimit(usableWindow int64) int64 {
	var capTokens int64 = DefaultAutoCompactMaxTokens
	if cfg := Get(); cfg != nil && cfg.AutoCompactMaxTokens > 0 {
		capTokens = cfg.AutoCompactMaxTokens
	}
	return AutoCompactLimitWithCap(usableWindow, capTokens)
}

// AutoCompactLimitWithCap returns min(85% of usableWindow, capTokens).
// Pure helper so tests can check small (15,000) and large (1,000,000) windows
// without mutating global config.
func AutoCompactLimitWithCap(usableWindow, capTokens int64) int64 {
	if usableWindow <= 0 {
		return 0
	}
	pct := int64(float64(usableWindow) * 0.85)
	if capTokens > 0 && capTokens < pct {
		return capTokens
	}
	return pct
}

package config

// DefaultQuotaRedBelowPercent is the remaining share under which the quota
// line is shown in red (G17.14). Above it the line uses the normal text colour.
const DefaultQuotaRedBelowPercent float64 = 10

// QuotaRedBelow returns the configured threshold as a fraction (0..1).
func QuotaRedBelow() float64 {
	pct := DefaultQuotaRedBelowPercent
	if cfg := Get(); cfg != nil && cfg.QuotaRedBelowPercent > 0 {
		pct = cfg.QuotaRedBelowPercent
	}
	return pct / 100
}

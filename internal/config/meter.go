package config

// MeterEnabled reports whether the live token meter line is shown (G5.1). On by
// default; /settings "Live token meter" turns it off.
func MeterEnabled() bool { return cfg == nil || !cfg.TUI.MeterOff }

// MeterStyle is "auto", "compact" or "full".
func MeterStyle() string {
	if cfg != nil {
		switch cfg.TUI.MeterStyle {
		case "compact", "full":
			return cfg.TUI.MeterStyle
		}
	}
	return "auto"
}

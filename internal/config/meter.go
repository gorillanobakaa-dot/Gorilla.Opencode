package config

import "fmt"

// MeterEnabled reports whether the live token meter line is shown (G5.1). On by
// default; /settings "Live token meter" turns it off.
func MeterEnabled() bool { return cfg == nil || !cfg.TUI.MeterOff }

// ToggleMeterDetail flips the footer between the compact line and the detailed
// one (/tps) and returns true when detailed is now on.
func ToggleMeterDetail() (bool, error) {
	if cfg == nil {
		return false, fmt.Errorf("config not loaded")
	}
	next := "full"
	if MeterStyle() == "full" {
		next = "auto"
	}
	set := func(c *Config) { c.TUI.MeterStyle = next }
	set(cfg)
	return next == "full", updateCfgFile(set)
}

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

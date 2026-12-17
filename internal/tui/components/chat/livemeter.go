package chat

import (
	"fmt"
	"time"
)

// meterDur writes a duration for the meter line: "12s", "3m05s".
func meterDur(d time.Duration) string {
	s := int(d.Seconds())
	if s < 60 {
		return fmt.Sprintf("%ds", s)
	}
	return fmt.Sprintf("%dm%02ds", s/60, s%60)
}

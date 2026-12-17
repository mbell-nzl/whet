package display

import (
	"fmt"
	"time"
)

// FormatDate renders a date using the renderer's configured date format.
func (r Renderer) FormatDate(value time.Time) string {
	return value.Format(r.DateFormat)
}

// RelativeDate renders a human-friendly date relative to the supplied now time.
func (r Renderer) RelativeDate(value, now time.Time) string {
	days := calendarDayDiff(value, now)

	switch {
	case days == 0:
		return "today"
	case days == 1:
		return "tomorrow"
	case days == -1:
		return "yesterday"
	case days > 1 && days <= 7:
		return fmt.Sprintf("in %d days", days)
	case days < -1 && days >= -7:
		return fmt.Sprintf("%d days ago", -days)
	default:
		return r.FormatDate(value)
	}
}

func calendarDayDiff(value, now time.Time) int {
	location := now.Location()
	valueDay := startOfDay(value.In(location))
	nowDay := startOfDay(now.In(location))
	return int(valueDay.Sub(nowDay).Hours() / 24)
}

func startOfDay(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, value.Location())
}

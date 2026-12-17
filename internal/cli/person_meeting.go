package cli

import (
	"fmt"
	"time"

	"github.com/mbell-nzl/whet/internal/display"
)

func formatPersonMeeting(nextMeetingAt *time.Time, renderer display.Renderer, now time.Time) string {
	return formatPersonMeetingCell(nextMeetingAt, renderer, now)
}

func formatStatusMeetingCell(nextMeetingAt *time.Time, renderer display.Renderer, now time.Time) string {
	return formatPersonMeetingCell(nextMeetingAt, renderer, now)
}

func formatPersonMeetingCell(nextMeetingAt *time.Time, renderer display.Renderer, now time.Time) string {
	role, cell := personMeetingCellParts(nextMeetingAt, renderer, now)
	return renderer.Colorize(role, cell)
}

func personMeetingCellParts(nextMeetingAt *time.Time, renderer display.Renderer, now time.Time) (string, string) {
	if nextMeetingAt == nil {
		return "date", renderer.Symbol("nodata") + " not scheduled"
	}

	role, symbolName := personMeetingStyle(*nextMeetingAt, now)
	if role == "normal" {
		role = "date"
	}
	cell := renderer.Symbol(symbolName) + " " + "meeting " + formatPersonMeetingDate(*nextMeetingAt, renderer, now)
	return role, cell
}

func personMeetingStyle(nextMeetingAt time.Time, now time.Time) (string, string) {
	switch days := meetingDayDiff(nextMeetingAt, now); {
	case days < 0:
		return "overdue", "warning"
	case days <= 3:
		return "approaching", "scheduled"
	default:
		return "normal", "scheduled"
	}
}

func formatPersonMeetingDate(nextMeetingAt time.Time, renderer display.Renderer, now time.Time) string {
	meetingDate := nextMeetingAt.In(now.Location())
	relative := renderer.RelativeDate(meetingDate, now)
	if relative != renderer.FormatDate(meetingDate) {
		return relative
	}

	days := meetingDayDiff(nextMeetingAt, now)
	switch {
	case days > 7 && days <= 14:
		return fmt.Sprintf("in %d days", days)
	case days < -7 && days >= -14:
		return fmt.Sprintf("%d day%s ago", -days, plural(-days))
	default:
		return renderer.FormatDate(meetingDate)
	}
}

func meetingDayDiff(value time.Time, now time.Time) int {
	location := now.Location()
	valueDay := time.Date(
		value.In(location).Year(),
		value.In(location).Month(),
		value.In(location).Day(),
		0,
		0,
		0,
		0,
		location,
	)
	nowDay := time.Date(now.In(location).Year(), now.In(location).Month(), now.In(location).Day(), 0, 0, 0, 0, location)
	return int(valueDay.Sub(nowDay).Hours() / 24)
}

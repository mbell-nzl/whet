package cli

import (
	"regexp"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/display"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPersonMeetingCellParity(t *testing.T) {
	t.Parallel()

	utc := time.UTC
	auckland, err := time.LoadLocation("Pacific/Auckland")
	require.NoError(t, err)

	renderers := []struct {
		name     string
		renderer display.Renderer
	}{
		{
			name:     "color unicode",
			renderer: display.Renderer{Color: true, Unicode: true, DateFormat: "02 Jan 2006"},
		},
		{
			name:     "plain ascii",
			renderer: display.Renderer{Color: false, Unicode: false, DateFormat: "02 Jan 2006"},
		},
	}
	clocks := []struct {
		name string
		now  time.Time
	}{
		{name: "utc", now: time.Date(2026, time.April, 18, 12, 0, 0, 0, utc)},
		{name: "auckland", now: time.Date(2026, time.April, 18, 12, 0, 0, 0, auckland)},
	}
	cases := []struct {
		name string
		next func(time.Time) *time.Time
	}{
		{name: "overdue", next: meetingOffset(-1)},
		{name: "within three days", next: meetingOffset(2)},
		{name: "beyond three days", next: meetingOffset(10)},
		{name: "today", next: meetingOffset(0)},
		{name: "not scheduled", next: func(time.Time) *time.Time { return nil }},
	}

	for _, rendererCase := range renderers {
		rendererCase := rendererCase
		t.Run(rendererCase.name, func(t *testing.T) {
			t.Parallel()
			for _, clock := range clocks {
				clock := clock
				t.Run(clock.name, func(t *testing.T) {
					t.Parallel()
					for _, tc := range cases {
						tc := tc
						t.Run(tc.name, func(t *testing.T) {
							t.Parallel()
							next := tc.next(clock.now)

							statusCell := formatStatusMeetingCell(next, rendererCase.renderer, clock.now)
							personCell := formatPersonMeetingCell(next, rendererCase.renderer, clock.now)

							assert.Equal(t, personCell, statusCell)
						})
					}
				})
			}
		})
	}
}

func TestPersonMeetingCellRendering(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.April, 18, 12, 0, 0, 0, time.UTC)
	renderer := display.Renderer{Color: true, Unicode: true, DateFormat: "02 Jan 2006"}

	cases := []struct {
		name string
		next *time.Time
		want string
	}{
		{
			name: "overdue uses warning symbol and overdue tint",
			next: timePtr(now.AddDate(0, 0, -1)),
			want: "\x1b[31m\u26a0 meeting yesterday\x1b[0m",
		},
		{
			name: "within three days uses scheduled symbol and approaching tint",
			next: timePtr(now.AddDate(0, 0, 2)),
			want: "\x1b[33m\u25c6 meeting in 2 days\x1b[0m",
		},
		{
			name: "beyond three days dims the full scheduled cell",
			next: timePtr(now.AddDate(0, 0, 10)),
			want: "\x1b[2m\u25c6 meeting in 10 days\x1b[0m",
		},
		{
			name: "today uses scheduled symbol and approaching tint",
			next: timePtr(now),
			want: "\x1b[33m\u25c6 meeting today\x1b[0m",
		},
		{
			name: "not scheduled dims the full cell",
			next: nil,
			want: "\x1b[2m\u25cb not scheduled\x1b[0m",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, formatPersonMeetingCell(tc.next, renderer, now))
			assert.Equal(t, tc.want, formatStatusMeetingCell(tc.next, renderer, now))
		})
	}
}

func TestPersonMeetingCellPlainASCIIDegradation(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.April, 18, 12, 0, 0, 0, time.UTC)
	renderer := display.Renderer{Color: false, Unicode: false, DateFormat: "02 Jan 2006"}

	cases := []struct {
		name string
		next *time.Time
		want string
	}{
		{name: "overdue", next: timePtr(now.AddDate(0, 0, -1)), want: "[!] meeting yesterday"},
		{name: "within three days", next: timePtr(now.AddDate(0, 0, 2)), want: "[>] meeting in 2 days"},
		{name: "beyond three days", next: timePtr(now.AddDate(0, 0, 10)), want: "[>] meeting in 10 days"},
		{name: "today", next: timePtr(now), want: "[>] meeting today"},
		{name: "not scheduled", next: nil, want: "[ ] not scheduled"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, formatPersonMeetingCell(tc.next, renderer, now))
			assert.Equal(t, tc.want, formatStatusMeetingCell(tc.next, renderer, now))
		})
	}
}

func TestFormatStatusRightAlignedMeetingCell_ColorizesLeadingPadding(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.April, 18, 12, 0, 0, 0, time.UTC)
	renderer := display.Renderer{Color: true, Unicode: false, DateFormat: "02 Jan 2006"}

	cases := []struct {
		name     string
		next     *time.Time
		wantRole string
		wantCell string
	}{
		{
			name:     "approaching cell keeps padding inside tint",
			next:     timePtr(now.AddDate(0, 0, 1)),
			wantRole: "approaching",
			wantCell: "[>] meeting tomorrow",
		},
		{
			name:     "overdue cell keeps padding inside tint",
			next:     timePtr(now.AddDate(0, 0, -1)),
			wantRole: "overdue",
			wantCell: "[!] meeting yesterday",
		},
		{
			name:     "not scheduled cell keeps padding inside tint",
			next:     nil,
			wantRole: "date",
			wantCell: "[ ] not scheduled",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := formatStatusRightAlignedMeetingCell(tc.next, renderer, now)
			plain := stripMeetingANSI(got)

			assert.Len(t, []rune(plain), statusSummaryMeetingWidth)
			assert.True(t, regexp.MustCompile(
				regexp.QuoteMeta(renderer.ColorCode(tc.wantRole))+` +`+regexp.QuoteMeta(tc.wantCell)+`\x1b\[0m$`,
			).MatchString(got), got)
		})
	}
}

func meetingOffset(days int) func(time.Time) *time.Time {
	return func(now time.Time) *time.Time {
		return timePtr(now.AddDate(0, 0, days))
	}
}

func stripMeetingANSI(value string) string {
	return regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(value, "")
}

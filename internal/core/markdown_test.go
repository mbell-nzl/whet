package core

import (
	"testing"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateMeetingMarkdown(t *testing.T) {
	t.Parallel()

	markdown, err := GenerateMeetingMarkdown("Alex Chen", "2026-04-02", markdownTemplateFixture())

	require.NoError(t, err)
	assert.Contains(t, markdown, "---")
	assert.Contains(t, markdown, "person: Alex Chen")
	assert.Contains(t, markdown, "date: 2026-04-02")
	assert.Contains(t, markdown, "template: default")
	assert.Contains(t, markdown, "## Catch-up / Personal")
	assert.Contains(t, markdown, "<!-- Start with wins and blockers. -->")
	assert.Contains(t, markdown, "## Action Items")
}

func TestParseMeetingMarkdown(t *testing.T) {
	t.Parallel()

	parsed, err := ParseMeetingMarkdown(`
---
person: Alex Chen
date: 2026-04-02
template: default
---

## Catch-up / Personal
<!-- Start with wins and blockers. -->

Discussed **launch** status.

## Parking Lot

Need to revisit this next month.

## Action Items

- Send follow-up
`, markdownTemplateFixture())

	require.NoError(t, err)
	assert.Equal(t, "Discussed **launch** status.", parsed.Sections["Catch-up / Personal"])
	assert.Equal(t, "- Send follow-up", parsed.Sections["Action Items"])
	require.Len(t, parsed.Extras, 1)
	assert.Equal(t, "Parking Lot", parsed.Extras[0].Heading)
	assert.Equal(t, "Need to revisit this next month.", parsed.Extras[0].Content)
}

func TestParseMeetingMarkdown_RejectsMissingRecognizedSections(t *testing.T) {
	t.Parallel()

	_, err := ParseMeetingMarkdown(`
---
person: Alex Chen
date: 2026-04-02
template: default
---

## Parking Lot

Need to revisit this next month.
`, markdownTemplateFixture())

	assert.ErrorContains(t, err, "recognizable section headings")
}

func TestMeetingDraftFilename(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "whet-meet-alex-chen-2026-04-02.md", MeetingDraftFilename("Alex Chen", "2026-04-02"))
}

func markdownTemplateFixture() *db.MeetingTemplate {
	return &db.MeetingTemplate{
		Name: "default",
		Sections: []*db.MeetingTemplateSection{
			{
				Name:        "Catch-up / Personal",
				Description: "Start with wins and blockers.",
				SortOrder:   1,
			},
			{
				Name:      "Action Items",
				SortOrder: 2,
			},
		},
	}
}

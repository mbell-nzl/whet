package core

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// ParsedMarkdownExtra captures a level-2 heading that did not match a template section.
type ParsedMarkdownExtra struct {
	Heading string
	Content string
}

// ParsedMeetingMarkdown contains the recognized section content plus any extra headings.
type ParsedMeetingMarkdown struct {
	Sections map[string]string
	Extras   []ParsedMarkdownExtra
}

type markdownHeading struct {
	Text      string
	StartLine int
}

var draftFilenameCleaner = regexp.MustCompile(`[^a-z0-9]+`)

// GenerateMeetingMarkdown renders a draft meeting markdown document from a template.
func GenerateMeetingMarkdown(personName string, meetingDate string, tmpl *db.MeetingTemplate) (string, error) {
	if strings.TrimSpace(personName) == "" {
		return "", fmt.Errorf("person name is required")
	}
	if strings.TrimSpace(meetingDate) == "" {
		return "", fmt.Errorf("meeting date is required")
	}
	if tmpl == nil {
		return "", fmt.Errorf("meeting template is required")
	}

	var out strings.Builder
	out.WriteString("---\n")
	out.WriteString("person: " + strings.TrimSpace(personName) + "\n")
	out.WriteString("date: " + strings.TrimSpace(meetingDate) + "\n")
	out.WriteString("template: " + strings.TrimSpace(tmpl.Name) + "\n")
	out.WriteString("---\n")

	sections := slices.Clone(tmpl.Sections)
	slices.SortFunc(sections, func(left, right *db.MeetingTemplateSection) int {
		if left.SortOrder != right.SortOrder {
			return left.SortOrder - right.SortOrder
		}
		return strings.Compare(left.Name, right.Name)
	})

	for _, section := range sections {
		out.WriteString("\n## " + section.Name + "\n")
		if strings.TrimSpace(section.Description) != "" {
			out.WriteString("<!-- " + strings.TrimSpace(section.Description) + " -->\n")
		}
		out.WriteString("\n")
	}

	return out.String(), nil
}

// ParseMeetingMarkdown parses authored markdown into template-aligned section content.
func ParseMeetingMarkdown(source string, tmpl *db.MeetingTemplate) (*ParsedMeetingMarkdown, error) {
	if tmpl == nil {
		return nil, fmt.Errorf("meeting template is required")
	}

	sourceBytes := []byte(source)
	document := goldmark.New().Parser().Parse(text.NewReader(sourceBytes))
	headings := collectLevel2Headings(document, sourceBytes)
	if len(headings) == 0 {
		return nil, fmt.Errorf("meeting markdown did not contain any recognizable section headings")
	}

	lines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	sections := make(map[string]string, len(tmpl.Sections))
	knownSections := make(map[string]string, len(tmpl.Sections))
	for _, section := range tmpl.Sections {
		knownSections[strings.ToLower(strings.TrimSpace(section.Name))] = section.Name
	}

	var extras []ParsedMarkdownExtra
	for i, heading := range headings {
		endLine := len(lines)
		if i+1 < len(headings) {
			endLine = headings[i+1].StartLine
		}
		body := sectionBody(lines, heading.StartLine, endLine)
		if canonical, ok := knownSections[strings.ToLower(strings.TrimSpace(heading.Text))]; ok {
			sections[canonical] = body
			continue
		}
		extras = append(extras, ParsedMarkdownExtra{Heading: heading.Text, Content: body})
	}

	if len(sections) == 0 {
		return nil, fmt.Errorf("meeting markdown did not contain any recognizable section headings")
	}

	return &ParsedMeetingMarkdown{Sections: sections, Extras: extras}, nil
}

// MeetingDraftFilename returns a recognizable markdown filename for authoring.
func MeetingDraftFilename(personName string, meetingDate string) string {
	personSlug := strings.ToLower(strings.TrimSpace(personName))
	personSlug = draftFilenameCleaner.ReplaceAllString(personSlug, "-")
	personSlug = strings.Trim(personSlug, "-")
	if personSlug == "" {
		personSlug = "person"
	}
	return filepath.Base(fmt.Sprintf("whet-meet-%s-%s.md", personSlug, strings.TrimSpace(meetingDate)))
}

func collectLevel2Headings(document ast.Node, source []byte) []markdownHeading {
	var headings []markdownHeading
	lines := strings.Split(strings.ReplaceAll(string(source), "\r\n", "\n"), "\n")
	err := ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		heading, ok := node.(*ast.Heading)
		if !ok || heading.Level != 2 || heading.Lines().Len() == 0 {
			return ast.WalkContinue, nil
		}
		startLine := bytes.Count(source[:heading.Lines().At(0).Start], []byte{'\n'})
		if !isATXLevel2Heading(lines, startLine) {
			return ast.WalkContinue, nil
		}
		headings = append(headings, markdownHeading{
			Text:      headingText(heading, source),
			StartLine: startLine,
		})
		return ast.WalkContinue, nil
	})
	if err != nil {
		return nil
	}
	return headings
}

func isATXLevel2Heading(lines []string, startLine int) bool {
	if startLine < 0 || startLine >= len(lines) {
		return false
	}
	line := strings.TrimSpace(lines[startLine])
	return strings.HasPrefix(line, "## ")
}

func headingText(heading *ast.Heading, source []byte) string {
	var out strings.Builder
	for child := heading.FirstChild(); child != nil; child = child.NextSibling() {
		out.WriteString(inlineNodeText(child, source))
	}
	return strings.TrimSpace(out.String())
}

func inlineNodeText(node ast.Node, source []byte) string {
	if textNode, ok := node.(*ast.Text); ok {
		return string(textNode.Segment.Value(source))
	}

	var out strings.Builder
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		out.WriteString(inlineNodeText(child, source))
	}
	return out.String()
}

func sectionBody(lines []string, startLine int, endLine int) string {
	if startLine+1 >= len(lines) || startLine+1 >= endLine {
		return ""
	}
	body := strings.Join(lines[startLine+1:endLine], "\n")
	body = stripLeadingGuideComment(body)
	return strings.Trim(body, "\n")
}

func stripLeadingGuideComment(body string) string {
	lines := strings.Split(body, "\n")
	for len(lines) > 0 {
		trimmed := strings.TrimSpace(lines[0])
		if trimmed == "" {
			lines = lines[1:]
			continue
		}
		if strings.HasPrefix(trimmed, "<!--") && strings.HasSuffix(trimmed, "-->") {
			lines = lines[1:]
			continue
		}
		break
	}
	return strings.Join(lines, "\n")
}

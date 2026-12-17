package markdown

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

var notesImportDateLayouts = []string{
	"2006-01-02",
	"02/01/2006",
	"January 2, 2006",
	"2 January 2006",
}

// ImportedNote is one note entry parsed from a markdown import source.
type ImportedNote struct {
	Date          time.Time
	Content       string
	SourceHeading string
}

// NotesImportResult is the parsed import plan plus any fallback warnings.
type NotesImportResult struct {
	Notes    []ImportedNote
	Warnings []string
}

type importHeading struct {
	Text      string
	StartLine int
}

// ParseNotesImport parses markdown notes using level-2 date headings.
func ParseNotesImport(source string, modifiedAt time.Time) (*NotesImportResult, error) {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	result := &NotesImportResult{}
	headings := importLevel2Headings(source)
	if len(headings) == 0 {
		addWholeFileFallback(result, source, modifiedAt)
		return result, nil
	}

	lines := strings.Split(source, "\n")
	for i, heading := range headings {
		endLine := len(lines)
		if i+1 < len(headings) {
			endLine = headings[i+1].StartLine
		}
		body := strings.Join(lines[heading.StartLine+1:endLine], "\n")
		if err := addHeadingNotes(result, heading.Text, body, modifiedAt); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func addWholeFileFallback(result *NotesImportResult, source string, modifiedAt time.Time) {
	text := strings.TrimSpace(markdownDocumentText(source, true))
	if text == "" {
		return
	}
	result.Warnings = append(result.Warnings,
		"no recognizable `##` headings found; imported entire file using file modification date")
	result.Notes = append(result.Notes, ImportedNote{Date: modifiedAt, Content: text})
}

func addHeadingNotes(result *NotesImportResult, heading string, body string, modifiedAt time.Time) error {
	parsedDate, ok := parseImportDate(heading)
	if !ok {
		text := strings.TrimSpace(markdownDocumentText(body, false))
		if text != "" {
			result.Notes = append(result.Notes, ImportedNote{
				Date:          modifiedAt,
				Content:       text,
				SourceHeading: heading,
			})
		}
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("heading %q is not a recognized date; imported its content using file modification date", heading))
		return nil
	}

	blocks := markdownBlocks(body, false)
	for _, block := range blocks {
		text := strings.TrimSpace(block)
		if text == "" {
			continue
		}
		result.Notes = append(result.Notes, ImportedNote{
			Date:          parsedDate,
			Content:       text,
			SourceHeading: heading,
		})
	}
	return nil
}

func parseImportDate(value string) (time.Time, bool) {
	trimmed := strings.TrimSpace(value)
	for _, layout := range notesImportDateLayouts {
		parsed, err := time.Parse(layout, trimmed)
		if err == nil {
			return parsed.UTC(), true
		}
	}
	return time.Time{}, false
}

func importLevel2Headings(source string) []importHeading {
	sourceBytes := []byte(source)
	document := goldmark.New().Parser().Parse(text.NewReader(sourceBytes))
	lines := strings.Split(source, "\n")
	var headings []importHeading
	_ = ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		heading, ok := node.(*ast.Heading)
		if !ok || heading.Level != 2 || heading.Lines().Len() == 0 {
			return ast.WalkContinue, nil
		}
		startLine := bytes.Count(sourceBytes[:heading.Lines().At(0).Start], []byte{'\n'})
		if !isATXImportHeading(lines, startLine) {
			return ast.WalkContinue, nil
		}
		headings = append(headings, importHeading{
			Text:      nodeInlineText(heading, sourceBytes),
			StartLine: startLine,
		})
		return ast.WalkContinue, nil
	})
	return headings
}

func isATXImportHeading(lines []string, startLine int) bool {
	if startLine < 0 || startLine >= len(lines) {
		return false
	}
	return strings.HasPrefix(strings.TrimSpace(lines[startLine]), "## ")
}

func markdownDocumentText(source string, includeHeadings bool) string {
	return strings.Join(markdownBlocks(source, includeHeadings), "\n\n")
}

func markdownBlocks(source string, includeHeadings bool) []string {
	sourceBytes := []byte(source)
	document := goldmark.New().Parser().Parse(text.NewReader(sourceBytes))
	var blocks []string
	for child := document.FirstChild(); child != nil; child = child.NextSibling() {
		blocks = append(blocks, collectMarkdownBlocks(child, sourceBytes, includeHeadings)...)
	}
	return blocks
}

func collectMarkdownBlocks(node ast.Node, source []byte, includeHeadings bool) []string {
	switch typed := node.(type) {
	case *ast.Heading:
		if !includeHeadings {
			return nil
		}
		text := strings.TrimSpace(nodeInlineText(typed, source))
		if text == "" {
			return nil
		}
		return []string{text}
	case *ast.Paragraph:
		text := strings.TrimSpace(nodeInlineText(typed, source))
		if text == "" {
			return nil
		}
		return []string{text}
	case *ast.List:
		var blocks []string
		for item := typed.FirstChild(); item != nil; item = item.NextSibling() {
			text := strings.TrimSpace(listItemText(item, source))
			if text != "" {
				blocks = append(blocks, text)
			}
		}
		return blocks
	default:
		return nil
	}
}

func listItemText(node ast.Node, source []byte) string {
	var parts []string
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		text := strings.TrimSpace(nodeInlineText(child, source))
		if text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n")
}

func nodeInlineText(node ast.Node, source []byte) string {
	var out strings.Builder
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		appendInlineText(&out, child, source)
	}
	return strings.TrimSpace(out.String())
}

func appendInlineText(out *strings.Builder, node ast.Node, source []byte) {
	switch typed := node.(type) {
	case *ast.Text:
		out.WriteString(string(typed.Segment.Value(source)))
		if typed.HardLineBreak() || typed.SoftLineBreak() {
			out.WriteString("\n")
		}
	default:
		for child := node.FirstChild(); child != nil; child = child.NextSibling() {
			appendInlineText(out, child, source)
		}
	}
}

package docgen

import (
	"regexp"
	"strings"
)

type TemplateHeading struct {
	Title string
	Level int
}

type TemplateSectionContent struct {
	Title   string
	Level   int
	Content string
}

type markdownSection struct {
	Title   string
	Content string
}

var markdownHeadingRe = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
var leadingListMarkerRe = regexp.MustCompile(`^(?:[-*+]\s+|\d+[.)]\s+)`)
var leadingHeadingNumberRe = regexp.MustCompile(`^\d+(?:\.\d+)*[.)]?\s+`)

func ExtractTemplateSections(markdown string, headings []TemplateHeading) []TemplateSectionContent {
	if len(headings) == 0 {
		return nil
	}

	ordered := make([]TemplateSectionContent, 0, len(headings))
	indexByKey := make(map[string]int, len(headings))
	for _, heading := range headings {
		key := normalizeTemplateKey(heading.Title)
		if key == "" {
			continue
		}
		if _, exists := indexByKey[key]; exists {
			continue
		}
		indexByKey[key] = len(ordered)
		ordered = append(ordered, TemplateSectionContent{Title: heading.Title, Level: heading.Level})
	}

	if len(ordered) == 0 {
		return nil
	}

	sections := parseMarkdownSections(markdown)
	if len(sections) == 0 {
		return ordered
	}

	used := make([]bool, len(sections))

	for i := range ordered {
		key := normalizeTemplateKey(ordered[i].Title)
		if key == "" {
			continue
		}
		for j, sec := range sections {
			if used[j] {
				continue
			}
			if normalizeTemplateKey(sec.Title) == key {
				ordered[i].Content = strings.TrimSpace(sec.Content)
				used[j] = true
				break
			}
		}
	}

	nextSection := 0
	for i := range ordered {
		if strings.TrimSpace(ordered[i].Content) != "" {
			continue
		}

		for nextSection < len(sections) && used[nextSection] {
			nextSection++
		}
		if nextSection >= len(sections) {
			break
		}

		ordered[i].Content = strings.TrimSpace(sections[nextSection].Content)
		used[nextSection] = true
		nextSection++
	}

	return ordered
}

func parseMarkdownSections(markdown string) []markdownSection {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	sections := make([]markdownSection, 0)

	currentTitle := ""
	var currentContent strings.Builder

	flush := func() {
		if strings.TrimSpace(currentTitle) == "" {
			currentContent.Reset()
			return
		}
		sections = append(sections, markdownSection{
			Title:   strings.TrimSpace(currentTitle),
			Content: strings.TrimSpace(currentContent.String()),
		})
		currentContent.Reset()
	}

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if heading, ok := parseMarkdownHeading(trimmed); ok {
			flush()
			currentTitle = heading
			continue
		}

		if i+1 < len(lines) {
			next := strings.TrimSpace(lines[i+1])
			if heading, ok := parseSetextHeading(trimmed, next); ok {
				flush()
				currentTitle = heading
				i++
				continue
			}
		}

		if strings.TrimSpace(currentTitle) != "" {
			currentContent.WriteString(stripMarkdownForWord(line))
			currentContent.WriteString("\n")
		}
	}

	flush()
	return sections
}

func parseMarkdownHeading(line string) (string, bool) {
	matches := markdownHeadingRe.FindStringSubmatch(line)
	if len(matches) < 3 {
		return "", false
	}
	return strings.TrimSpace(matches[2]), true
}

func parseSetextHeading(line, underline string) (string, bool) {
	if strings.TrimSpace(line) == "" {
		return "", false
	}
	if isSetextUnderline(underline) {
		return strings.TrimSpace(line), true
	}
	return "", false
}

func isSetextUnderline(line string) bool {
	line = strings.TrimSpace(line)
	if len(line) < 3 {
		return false
	}
	for _, ch := range line {
		if ch != '-' && ch != '=' {
			return false
		}
	}
	return true
}

func stripMarkdownForWord(line string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return ""
	}
	trimmed = strings.TrimPrefix(trimmed, "#")
	trimmed = strings.TrimSpace(trimmed)
	trimmed = leadingHeadingNumberRe.ReplaceAllString(trimmed, "")
	trimmed = leadingListMarkerRe.ReplaceAllString(trimmed, "")
	return trimmed
}

func normalizeTemplateKey(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.NewReplacer(
		"á", "a",
		"é", "e",
		"í", "i",
		"ó", "o",
		"ú", "u",
		"ü", "u",
		"ñ", "n",
		".", "",
		",", "",
		":", "",
		";", "",
		" ", "",
		"-", "",
		"_", "",
		"/", "",
	).Replace(value)
	return value
}

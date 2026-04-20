package docx

import (
	"archive/zip"
	"bytes"
	appdocgen "contextree/internal/application/docgen"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type headingPattern struct {
	Style string
	Level int
}

type styleMetadata struct {
	IsHeading bool
	Level     int
}

var (
	paragraphRe     = regexp.MustCompile(`(?s)<w:p\b.*?</w:p>`)
	paragraphTextRe = regexp.MustCompile(`(?s)<w:t[^>]*>(.*?)</w:t>`)
	headingStyleRe  = regexp.MustCompile(`(?i)<w:pStyle[^>]*w:val=["']([^"']+)["']`)
	outlineLevelRe  = regexp.MustCompile(`(?i)<w:outlineLvl[^>]*w:val=["']([^"']+)["']`)
	styleBlockRe    = regexp.MustCompile(`(?si)<w:style\b[^>]*w:type=["']paragraph["'][^>]*>.*?</w:style>`)
	styleIDRe       = regexp.MustCompile(`(?i)<w:style\b[^>]*w:styleId=["']([^"']+)["']`)
	styleNameRe     = regexp.MustCompile(`(?i)<w:name[^>]*w:val=["']([^"']+)["']`)
	levelInStyleRe  = regexp.MustCompile(`([1-9])`)
)

var headingPatterns = []headingPattern{
	{Style: "title", Level: 1},
	{Style: "subtitle", Level: 1},
	{Style: "heading1", Level: 1},
	{Style: "heading2", Level: 2},
	{Style: "heading3", Level: 3},
	{Style: "heading4", Level: 4},
	{Style: "heading5", Level: 5},
	{Style: "heading6", Level: 6},
	{Style: "heading7", Level: 7},
	{Style: "heading8", Level: 8},
	{Style: "heading9", Level: 9},
}

func ReadTemplateHeadings(path string) ([]appdocgen.TemplateHeading, error) {
	data, err := readDocxEntry(path, "word/document.xml")
	if err != nil {
		return nil, err
	}

	styles := readStylesMetadata(path)

	body, err := extractBody(string(data))
	if err != nil {
		return nil, err
	}

	var headings []appdocgen.TemplateHeading
	for _, paragraph := range paragraphRe.FindAllString(body, -1) {
		if !isHeadingParagraph(paragraph, styles) {
			continue
		}

		title := strings.TrimSpace(extractParagraphText(paragraph))
		if title == "" {
			continue
		}

		headings = append(headings, appdocgen.TemplateHeading{
			Title: title,
			Level: headingLevel(paragraph, styles),
		})
	}

	if len(headings) == 0 {
		return nil, fmt.Errorf("la plantilla no contiene headings detectables (usa estilos de encabezado como Heading1..9 o Encabezado1..9)")
	}

	return headings, nil
}

func WriteFromTemplate(templatePath, outputPath string, sections []appdocgen.TemplateSectionContent, title string) error {
	data, err := os.ReadFile(templatePath)
	if err != nil {
		return err
	}

	styles := readStylesMetadata(templatePath)

	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}

	buf := &bytes.Buffer{}
	zw := zip.NewWriter(buf)

	for _, file := range reader.File {
		rc, err := file.Open()
		if err != nil {
			return err
		}

		var fileData []byte
		if file.Name == "word/document.xml" {
			content, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return err
			}

			documentXML, err := buildDocumentXML(string(content), sections, styles, title)
			if err != nil {
				return err
			}
			fileData = []byte(documentXML)
		} else {
			fileData, err = io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return err
			}
		}

		w, err := zw.Create(file.Name)
		if err != nil {
			return err
		}
		if _, err := w.Write(fileData); err != nil {
			return err
		}
	}

	if err := zw.Close(); err != nil {
		return err
	}

	return os.WriteFile(outputPath, buf.Bytes(), 0644)
}

func buildDocumentXML(documentXML string, sections []appdocgen.TemplateSectionContent, styles map[string]styleMetadata, title string) (string, error) {
	startTag := "<w:body>"
	endTag := "</w:body>"
	start := strings.Index(documentXML, startTag)
	end := strings.LastIndex(documentXML, endTag)
	if start < 0 || end < 0 || end <= start {
		return "", fmt.Errorf("documento docx no contiene body valido")
	}

	bodyPrefix := documentXML[:start+len(startTag)]
	body := documentXML[start+len(startTag) : end]
	bodySuffix := documentXML[end:]

	var out strings.Builder
	if strings.TrimSpace(title) != "" {
		out.WriteString(titleParagraphXML(title, 1))
		out.WriteString("<w:p/>")
	}
	sectionIdx := 0
	last := 0
	seenHeading := false

	for _, match := range paragraphRe.FindAllStringIndex(body, -1) {
		out.WriteString(body[last:match[0]])

		paragraph := body[match[0]:match[1]]
		if isHeadingParagraph(paragraph, styles) {
			seenHeading = true
			out.WriteString(paragraph)
			if sectionIdx < len(sections) {
				out.WriteString(sectionContentToParagraphs(sections[sectionIdx].Content))
				sectionIdx++
			}
		} else if !seenHeading {
			out.WriteString(paragraph)
		}

		last = match[1]
	}

	out.WriteString(body[last:])

	return bodyPrefix + out.String() + bodySuffix, nil
}

func titleParagraphXML(title string, level int) string {
	size := 28
	switch level {
	case 1:
		size = 32
	case 2:
		size = 28
	case 3:
		size = 24
	default:
		size = 28
	}

	return fmt.Sprintf(`<w:p><w:r><w:rPr><w:b/><w:sz w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, size, xmlEscape(title))
}

func sectionContentToParagraphs(content string) string {
	text := strings.TrimSpace(content)
	if text == "" {
		return ""
	}

	parts := splitParagraphs(text)
	var b strings.Builder
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			b.WriteString("<w:p/>")
			continue
		}
		b.WriteString("<w:p><w:r><w:t xml:space=\"preserve\">")
		b.WriteString(xmlEscape(normalizeParagraphText(part)))
		b.WriteString("</w:t></w:r></w:p>")
	}

	return b.String()
}

func splitParagraphs(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	chunks := strings.Split(text, "\n\n")
	return chunks
}

func normalizeParagraphText(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Join(lines, " ")
}

func readDocxEntry(path string, entry string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}

	for _, file := range reader.File {
		if file.Name != entry {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(rc)
	}

	return nil, fmt.Errorf("entrada %s no encontrada en docx", entry)
}

func extractBody(documentXML string) (string, error) {
	startTag := "<w:body>"
	endTag := "</w:body>"
	start := strings.Index(documentXML, startTag)
	end := strings.LastIndex(documentXML, endTag)
	if start < 0 || end < 0 || end <= start {
		return "", fmt.Errorf("no se pudo localizar w:body en el documento")
	}
	return documentXML[start+len(startTag) : end], nil
}

func isHeadingParagraph(paragraph string, styles map[string]styleMetadata) bool {
	lower := strings.ToLower(paragraph)
	if strings.Contains(lower, "w:pstyle") {
		if style := paragraphStyle(paragraph); style != "" {
			if meta, ok := styles[normalizeStyleKey(style)]; ok && meta.IsHeading {
				return true
			}

			normalizedStyle := normalizeStyleKey(style)
			for _, pattern := range headingPatterns {
				if normalizedStyle == normalizeStyleKey(pattern.Style) {
					return true
				}
			}

			if guessHeadingLevelFromStyle(style) > 0 {
				return true
			}
		}
	}

	return outlineLevel(paragraph) >= 0
}

func headingLevel(paragraph string, styles map[string]styleMetadata) int {
	if style := paragraphStyle(paragraph); style != "" {
		if meta, ok := styles[normalizeStyleKey(style)]; ok && meta.IsHeading && meta.Level > 0 {
			return meta.Level
		}

		normalizedStyle := normalizeStyleKey(style)
		for _, pattern := range headingPatterns {
			if normalizedStyle == normalizeStyleKey(pattern.Style) {
				return pattern.Level
			}
		}

		if guessed := guessHeadingLevelFromStyle(style); guessed > 0 {
			return guessed
		}
	}

	if level := outlineLevel(paragraph); level >= 0 {
		return level + 1
	}

	return 1
}

func paragraphStyle(paragraph string) string {
	matches := headingStyleRe.FindStringSubmatch(paragraph)
	if len(matches) < 2 {
		return ""
	}
	return strings.TrimSpace(matches[1])
}

func outlineLevel(paragraph string) int {
	matches := outlineLevelRe.FindStringSubmatch(paragraph)
	if len(matches) < 2 {
		return -1
	}
	level, err := strconv.Atoi(strings.TrimSpace(matches[1]))
	if err != nil {
		return -1
	}
	return level
}

func extractParagraphText(paragraph string) string {
	matches := paragraphTextRe.FindAllStringSubmatch(paragraph, -1)
	if len(matches) == 0 {
		return ""
	}

	var parts []string
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		parts = append(parts, xmlUnescape(match[1]))
	}

	return strings.Join(parts, "")
}

func readStylesMetadata(templatePath string) map[string]styleMetadata {
	data, err := readDocxEntry(templatePath, "word/styles.xml")
	if err != nil {
		return map[string]styleMetadata{}
	}

	styles := parseStylesMetadata(string(data))
	if len(styles) == 0 {
		return map[string]styleMetadata{}
	}

	return styles
}

func parseStylesMetadata(stylesXML string) map[string]styleMetadata {
	out := map[string]styleMetadata{}

	for _, block := range styleBlockRe.FindAllString(stylesXML, -1) {
		styleID := strings.TrimSpace(firstSubmatch(styleIDRe, block))
		if styleID == "" {
			continue
		}

		level := 0
		if outline := outlineLevel(block); outline >= 0 {
			level = outline + 1
		}

		if level == 0 {
			name := strings.TrimSpace(firstSubmatch(styleNameRe, block))
			if guessed := guessHeadingLevelFromStyle(name); guessed > 0 {
				level = guessed
			} else if guessed := guessHeadingLevelFromStyle(styleID); guessed > 0 {
				level = guessed
			}
		}

		if level == 0 {
			continue
		}

		out[normalizeStyleKey(styleID)] = styleMetadata{IsHeading: true, Level: level}
	}

	return out
}

func firstSubmatch(re *regexp.Regexp, s string) string {
	matches := re.FindStringSubmatch(s)
	if len(matches) < 2 {
		return ""
	}
	return matches[1]
}

func guessHeadingLevelFromStyle(style string) int {
	normalized := normalizeStyleKey(style)
	if normalized == "" {
		return 0
	}

	if !strings.Contains(normalized, "heading") && !strings.Contains(normalized, "encabezado") && !strings.Contains(normalized, "titulo") && !strings.Contains(normalized, "title") {
		return 0
	}

	if matches := levelInStyleRe.FindStringSubmatch(normalized); len(matches) == 2 {
		if level, err := strconv.Atoi(matches[1]); err == nil && level >= 1 && level <= 9 {
			return level
		}
	}

	return 1
}

func normalizeStyleKey(style string) string {
	style = strings.TrimSpace(strings.ToLower(style))
	style = strings.NewReplacer(
		"á", "a",
		"é", "e",
		"í", "i",
		"ó", "o",
		"ú", "u",
		"ü", "u",
		"ñ", "n",
		" ", "",
		"-", "",
		"_", "",
	).Replace(style)
	return style
}

func xmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	s = strings.ReplaceAll(s, "'", "&apos;")
	return s
}

func xmlUnescape(s string) string {
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", `"`)
	s = strings.ReplaceAll(s, "&apos;", "'")
	s = strings.ReplaceAll(s, "&amp;", "&")
	return s
}

package utils

import (
	"bufio"
	"bytes"
	"compress/flate"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

type Chapter struct {
	Title   string
	Content string
	Order   int
}

type Paragraph struct {
	Content       string
	StartPosition int
	EndPosition   int
}

var chapterPatterns = []*regexp.Regexp{
	regexp.MustCompile(`^卷[一二三四五六七八九十百千万]+[\s、．.．:：]`),
	regexp.MustCompile(`^第[一二三四五六七八九十百千万0-9]+[章节回卷篇][\s、．.．:：]`),
	regexp.MustCompile(`^【第[一二三四五六七八九十百千万0-9]+[章节回卷篇]】`),
	regexp.MustCompile(`^〔第[一二三四五六七八九十百千万0-9]+[章节回卷篇]〕`),
	regexp.MustCompile(`^\([一二三四五六七八九十百千万0-9]+\)[\s、．.．:：]`),
	regexp.MustCompile(`^[一二三四五六七八九十百千万]+、[\u4e00-\u9fa5]{2,}`),
}

func ParseTXTFile(filePath string) ([]*Chapter, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return ParseContent(string(content))
}

func ParseContent(content string) ([]*Chapter, error) {
	lines := strings.Split(content, "\n")
	var chapters []*Chapter
	var currentChapter *Chapter
	var currentContent strings.Builder
	order := 1

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if isChapterTitle(line) {
			if currentChapter != nil {
				currentChapter.Content = strings.TrimSpace(currentContent.String())
				chapters = append(chapters, currentChapter)
			}

			currentChapter = &Chapter{
				Title: line,
				Order: order,
			}
			order++
			currentContent.Reset()
		} else {
			if currentChapter == nil {
				currentChapter = &Chapter{
					Title: "序章",
					Order: order,
				}
				order++
			}
			currentContent.WriteString(line)
			currentContent.WriteString("\n")
		}
	}

	if currentChapter != nil {
		currentChapter.Content = strings.TrimSpace(currentContent.String())
		chapters = append(chapters, currentChapter)
	}

	if len(chapters) == 0 {
		chapters = append(chapters, &Chapter{
			Title:   "全文",
			Content: content,
			Order:   1,
		})
	}

	return chapters, nil
}

func isChapterTitle(line string) bool {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) == 0 || len(trimmed) > 100 {
		return false
	}

	for _, pattern := range chapterPatterns {
		if pattern.MatchString(trimmed) {
			return true
		}
	}

	return false
}

func SplitIntoParagraphs(content string) []*Paragraph {
	var paragraphs []*Paragraph

	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	currentPos := 0
	paraNum := 1

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if trimmed != "" {
			para := &Paragraph{
				Content:       trimmed,
				StartPosition: currentPos,
				EndPosition:   currentPos + len(trimmed),
			}
			paragraphs = append(paragraphs, para)
			paraNum++
		}

		currentPos += len(line) + 1
	}

	if len(paragraphs) == 0 {
		trimmed := strings.TrimSpace(content)
		if trimmed != "" {
			paragraphs = append(paragraphs, &Paragraph{
				Content:       trimmed,
				StartPosition: 0,
				EndPosition:   len(trimmed),
			})
		}
	}

	return paragraphs
}

func CountWords(text string) int {
	return utf8.RuneCountInString(strings.ReplaceAll(text, " ", ""))
}

func ExtractTextFromPDF(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	if !bytes.HasPrefix(data, []byte("%PDF")) {
		return "", nil
	}

	var allText strings.Builder

	streamRegex := regexp.MustCompile(`stream\r?\n(.*?)\r?\nendstream`)
	matches := streamRegex.FindAllSubmatch(data, -1)

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}

		streamData := match[1]
		decompressed, err := decompressStream(streamData)
		if err != nil {
			continue
		}

		text := extractTextFromStream(decompressed)
		if text != "" {
			allText.WriteString(text)
			allText.WriteString("\n")
		}
	}

	result := strings.TrimSpace(allText.String())
	if result == "" {
		pageTexts := extractTextWithLineParsing(data)
		result = strings.TrimSpace(pageTexts)
	}

	return result, nil
}

func decompressStream(data []byte) ([]byte, error) {
	reader := flate.NewReader(bytes.NewReader(data))
	defer reader.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, reader); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

var textOpRegex = regexp.MustCompile(`\(([^)]*)\)`)
var hexStrRegex = regexp.MustCompile(`<([0-9A-Fa-f]+)>`)
var tjRegex = regexp.MustCompile(`\[(.*?)\]\s*Tj`)
var tjArrayRegex = regexp.MustCompile(`\[(.*?)\]\s*TJ`)

func extractTextFromStream(streamData []byte) string {
	content := string(streamData)

	if !strings.Contains(content, "BT") || !strings.Contains(content, "ET") {
		return ""
	}

	var texts []string

	simpleMatches := textOpRegex.FindAllStringSubmatch(content, -1)
	for _, m := range simpleMatches {
		if len(m) >= 2 {
			t := unescapePDFString(m[1])
			if t != "" {
				texts = append(texts, t)
			}
		}
	}

	tjMatches := tjRegex.FindAllStringSubmatch(content, -1)
	for _, m := range tjMatches {
		if len(m) >= 2 {
			t := unescapePDFString(m[1])
			if t != "" {
				texts = append(texts, t)
			}
		}
	}

	tjArrayMatches := tjArrayRegex.FindAllStringSubmatch(content, -1)
	for _, m := range tjArrayMatches {
		if len(m) >= 2 {
			arrContent := m[1]
			parts := textOpRegex.FindAllStringSubmatch(arrContent, -1)
			for _, p := range parts {
				if len(p) >= 2 {
					t := unescapePDFString(p[1])
					if t != "" {
						texts = append(texts, t)
					}
				}
			}
			hexParts := hexStrRegex.FindAllStringSubmatch(arrContent, -1)
			for _, p := range hexParts {
				if len(p) >= 2 {
					t := decodeHexPDFString(p[1])
					if t != "" {
						texts = append(texts, t)
					}
				}
			}
		}
	}

	return strings.Join(texts, "")
}

func extractTextWithLineParsing(data []byte) string {
	content := string(data)

	var texts []string
	btEtRegex := regexp.MustCompile(`(?s)BT(.*?)ET`)
	blocks := btEtRegex.FindAllStringSubmatch(content, -1)

	for _, block := range blocks {
		if len(block) < 2 {
			continue
		}
		blockContent := block[1]

		strMatches := textOpRegex.FindAllStringSubmatch(blockContent, -1)
		for _, m := range strMatches {
			if len(m) >= 2 {
				t := unescapePDFString(m[1])
				if t != "" {
					texts = append(texts, t)
				}
			}
		}

		hexMatches := hexStrRegex.FindAllStringSubmatch(blockContent, -1)
		for _, m := range hexMatches {
			if len(m) >= 2 {
				t := decodeHexPDFString(m[1])
				if t != "" {
					texts = append(texts, t)
				}
			}
		}
	}

	return strings.Join(texts, " ")
}

func unescapePDFString(s string) string {
	s = strings.ReplaceAll(s, `\\`, `\x00BACKSLASH\x00`)
	s = strings.ReplaceAll(s, `\n`, "\n")
	s = strings.ReplaceAll(s, `\r`, "\r")
	s = strings.ReplaceAll(s, `\t`, "\t")
	s = strings.ReplaceAll(s, `\(`, "(")
	s = strings.ReplaceAll(s, `\)`, ")")
	s = strings.ReplaceAll(s, `\x00BACKSLASH\x00`, `\`)
	return s
}

func decodeHexPDFString(hexStr string) string {
	if len(hexStr)%2 != 0 {
		hexStr += "0"
	}

	var buf bytes.Buffer
	for i := 0; i < len(hexStr); i += 2 {
		var b byte
		for j := 0; j < 2; j++ {
			c := hexStr[i+j]
			switch {
			case c >= '0' && c <= '9':
				b = b<<4 | (c - '0')
			case c >= 'A' && c <= 'F':
				b = b<<4 | (c - 'A' + 10)
			case c >= 'a' && c <= 'f':
				b = b<<4 | (c - 'a' + 10)
			}
		}
		buf.WriteByte(b)
	}

	return buf.String()
}

func SanitizeFileName(name string) string {
	name = regexp.MustCompile(`[<>:"/\\|?*]`).ReplaceAllString(name, "_")
	name = strings.TrimSpace(name)
	if len(name) > 200 {
		name = name[:200]
	}
	return name
}

func DetectEncoding(data []byte) string {
	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		return "UTF-8-BOM"
	}
	if utf8.Valid(data) {
		return "UTF-8"
	}
	return "GBK"
}

func ConvertToUTF8(data []byte, encoding string) (string, error) {
	switch encoding {
	case "UTF-8-BOM":
		return string(data[3:]), nil
	case "UTF-8":
		return string(data), nil
	case "GBK":
		reader := transform.NewReader(bytes.NewReader(data), simplifiedchinese.GBK.NewDecoder())
		decoded, err := io.ReadAll(reader)
		if err != nil {
			return "", err
		}
		return string(decoded), nil
	default:
		return string(data), nil
	}
}

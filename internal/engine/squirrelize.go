package engine

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	koreanSuffix  = "람쥐"
	englishTail   = "quirrel"
	defaultSuffix = " 다람쥐"
)

type Style string

const (
	StyleClassic Style = "classic"
	StyleCute    Style = "cute"
	StyleChaos   Style = "chaos"
)

func ParseStyle(value string) (Style, error) {
	switch Style(value) {
	case "", StyleClassic:
		return StyleClassic, nil
	case StyleCute:
		return StyleCute, nil
	case StyleChaos:
		return StyleChaos, nil
	default:
		return "", fmt.Errorf("unknown style %q", value)
	}
}

// SquirrelizeLine transforms one line. Empty and whitespace-only lines are preserved.
func SquirrelizeLine(line string) string {
	return SquirrelizeLineWithStyle(line, StyleClassic)
}

// SquirrelizeLineWithStyle transforms one line with the selected style.
func SquirrelizeLineWithStyle(line string, style Style) string {
	if line == "" || strings.TrimSpace(line) == "" {
		return line
	}

	line = strings.TrimRightFunc(line, unicode.IsSpace)
	body, punctuation := splitTrailingPunctuation(line)
	if isSquirrelized(body) {
		return body + punctuation
	}

	var result string
	switch {
	case strings.HasSuffix(body, "다"):
		result = body + koreanSuffix
	case endsWithS(body):
		result = body + englishTail
	default:
		result = body + defaultSuffix
	}

	return applyStyle(result, style) + punctuation
}

// SquirrelizeLines transforms multiline input one line at a time.
func SquirrelizeLines(input string) string {
	return SquirrelizeLinesWithStyle(input, StyleClassic)
}

// SquirrelizeLinesWithStyle transforms multiline input one line at a time.
func SquirrelizeLinesWithStyle(input string, style Style) string {
	if input == "" {
		return ""
	}

	lines := strings.SplitAfter(input, "\n")
	var b strings.Builder
	for _, line := range lines {
		if line == "" {
			continue
		}

		lineEnding := ""
		content := line
		if strings.HasSuffix(content, "\n") {
			lineEnding = "\n"
			content = strings.TrimSuffix(content, "\n")
			if strings.HasSuffix(content, "\r") {
				content = strings.TrimSuffix(content, "\r")
				lineEnding = "\r\n"
			}
		}

		b.WriteString(SquirrelizeLineWithStyle(content, style))
		b.WriteString(lineEnding)
	}

	return b.String()
}

func applyStyle(text string, style Style) string {
	switch style {
	case StyleCute:
		return text + "~"
	case StyleChaos:
		return text + "!!!"
	default:
		return text
	}
}

func splitTrailingPunctuation(line string) (string, string) {
	body := line
	punctuation := ""

	for body != "" {
		r, size := utf8.DecodeLastRuneInString(body)
		if r == utf8.RuneError && size == 0 {
			break
		}
		if !isSentencePunctuation(r) {
			break
		}
		punctuation = body[len(body)-size:] + punctuation
		body = body[:len(body)-size]
	}

	return body, punctuation
}

func isSentencePunctuation(r rune) bool {
	switch r {
	case '.', '!', '?', ',', ';', ':', '。', '！', '？':
		return true
	default:
		return false
	}
}

func isSquirrelized(body string) bool {
	return strings.HasSuffix(body, koreanSuffix) ||
		strings.HasSuffix(body, englishTail) ||
		strings.HasSuffix(body, defaultSuffix)
}

func endsWithS(s string) bool {
	if s == "" {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(s)
	return r == 's' || r == 'S'
}

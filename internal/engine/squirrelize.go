package engine

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	koreanSuffix  = "람쥐"
	englishTail   = "quirrel"
	defaultSuffix = " 다람쥐"
)

// SquirrelizeLine transforms one line. Empty and whitespace-only lines are preserved.
func SquirrelizeLine(line string) string {
	if line == "" || strings.TrimSpace(line) == "" {
		return line
	}

	line = strings.TrimRightFunc(line, unicode.IsSpace)
	body, punctuation := splitTrailingPunctuation(line)
	if isSquirrelized(body) {
		return body + punctuation
	}

	switch {
	case strings.HasSuffix(body, "다"):
		return body + koreanSuffix + punctuation
	case endsWithS(body):
		return body + englishTail + punctuation
	default:
		return body + defaultSuffix + punctuation
	}
}

// SquirrelizeLines transforms multiline input one line at a time.
func SquirrelizeLines(input string) string {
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

		b.WriteString(SquirrelizeLine(content))
		b.WriteString(lineEnding)
	}

	return b.String()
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

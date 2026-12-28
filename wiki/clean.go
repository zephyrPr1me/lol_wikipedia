package wiki

import (
	"html"
	"regexp"
	"strings"
)

var (
	reRefBlock    = regexp.MustCompile(`(?is)<ref\b[^>]*>.*?</ref>`)
	reRefSelf     = regexp.MustCompile(`(?is)<ref\b[^/]*/\s*>`)
	reComment     = regexp.MustCompile(`(?s)<!--.*?-->`)
	reHTMLTag     = regexp.MustCompile(`(?s)<[^>]+>`)
	reBoldItalic  = regexp.MustCompile(`'{2,5}`)
	reMultiSpace  = regexp.MustCompile(`[ \t\x{00A0}]+`)
	reMultiNL     = regexp.MustCompile(`\n{3,}`)
	reExternalURL = regexp.MustCompile(`\[https?://[^\s\]]+\s+([^\]]+)\]`)
	reBareURL     = regexp.MustCompile(`\[https?://[^\s\]]+\]`)
)

func CleanWikitext(src string) string {
	s := reComment.ReplaceAllString(src, "")
	s = reRefBlock.ReplaceAllString(s, "")
	s = reRefSelf.ReplaceAllString(s, "")

	// Снимаем шаблоны {{...}} с учётом вложенности
	s = stripBalancedTemplates(s)

	// Обрабатываем [[...]] (файлы удаляем, ссылки разворачиваем)
	s = replaceWikiLinks(s)

	// Внешние ссылки [url текст] -> текст
	s = reExternalURL.ReplaceAllString(s, "$1")
	s = reBareURL.ReplaceAllString(s, "")

	// Оставшиеся теги, кавычки оформления и HTML-сущности (&nbsp;, &ndash; и т.д.)
	s = reHTMLTag.ReplaceAllString(s, "")
	s = reBoldItalic.ReplaceAllString(s, "")
	s = html.UnescapeString(s)

	// Нормализация пробелов и переносов
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		line = reMultiSpace.ReplaceAllString(line, " ")
		lines[i] = strings.TrimSpace(line)
	}
	s = strings.Join(lines, "\n")
	s = reMultiNL.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func stripBalancedTemplates(s string) string {
	var out strings.Builder
	out.Grow(len(s))

	depth := 0
	for i := 0; i < len(s); {
		if s[i] == '{' || s[i] == '}' {
			c := s[i]
			j := i
			for j < len(s) && s[j] == c {
				j++
			}
			run := j - i
			pairs := run / 2
			if pairs > 0 {
				if c == '{' {
					depth += pairs
				} else if depth > 0 {
					depth -= pairs
					if depth < 0 {
						depth = 0
					}
				}
				i = j
				continue
			}
		}
		if depth == 0 {
			out.WriteByte(s[i])
		}
		i++
	}
	return out.String()
}

func replaceWikiLinks(s string) string {
	var out strings.Builder
	out.Grow(len(s))

	for i := 0; i < len(s); {
		if i+1 < len(s) && s[i] == '[' && s[i+1] == '[' {
			end := findWikiLinkEnd(s, i+2)
			if end == -1 {
				out.WriteString(s[i:])
				break
			}
			inner := s[i+2 : end]
			out.WriteString(resolveWikiLink(inner))
			i = end + 2
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func findWikiLinkEnd(s string, start int) int {
	depth := 1
	for i := start; i+1 < len(s); i++ {
		if s[i] == '[' && s[i+1] == '[' {
			depth++
			i++
			continue
		}
		if s[i] == ']' && s[i+1] == ']' {
			depth--
			if depth == 0 {
				return i
			}
			i++
		}
	}
	return -1
}

func resolveWikiLink(inner string) string {
	lower := strings.ToLower(inner)
	// Файлы, категории и интервики-префиксы вырезаем
	for _, prefix := range []string{"file:", "image:", "category:", "файл:", "изображение:", "категория:"} {
		if strings.HasPrefix(lower, prefix) {
			return ""
		}
	}
	if idx := strings.LastIndex(inner, "|"); idx != -1 {
		return inner[idx+1:]
	}
	return inner
}

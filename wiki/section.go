package wiki

import "strings"

type Section struct {
	Title string
	Level int
	Raw   string
}


func (s *Section) Text() string {
	return s.Raw
}


func Parse(wikitext string) []*Section {
	lines := strings.Split(wikitext, "\n")
	sections := []*Section{{Title: "", Level: 0}}
	var buf []string

	flush := func() {
		sections[len(sections)-1].Raw = strings.Join(buf, "\n")
		buf = buf[:0]
	}

	for _, line := range lines {
		if title, level, ok := parseHeading(line); ok {
			flush()
			sections = append(sections, &Section{Title: title, Level: level})
			continue
		}
		buf = append(buf, line)
	}
	flush()

	return sections
}


func FindSection(sections []*Section, title string) *Section {
	for _, s := range sections {
		if strings.EqualFold(s.Title, title) {
			return s
		}
	}
	return nil
}


func parseHeading(line string) (title string, level int, ok bool) {
	line = strings.TrimRight(line, " \t\r")

	n := 0
	for n < len(line) && line[n] == '=' {
		n++
	}
	if n < 2 || n > 6 {
		return "", 0, false
	}
	if len(line) <= 2*n {
		return "", 0, false
	}

	m := 0
	for m < n && line[len(line)-1-m] == '=' {
		m++
	}
	if m != n {
		return "", 0, false
	}

	title = strings.TrimSpace(line[n : len(line)-n])
	if title == "" {
		return "", 0, false
	}
	return title, n, true
}
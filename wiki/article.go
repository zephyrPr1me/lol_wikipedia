package wiki

import (
	"encoding/json"
	"strings"
	"unicode"
)

type Article struct {
	Title    string    `json:"title"`
	Sections []Section `json:"sections"`
}

func (a Article) PlainText(skipTail bool) string {
	var b strings.Builder
	for _, s := range a.Sections {
		if skipTail && isTailSection(s.Title) {
			continue
		}
		if s.Text == "" {
			continue
		}
		if s.Title != "" {
			b.WriteString("## ")
			b.WriteString(s.Title)
			b.WriteString("\n\n")
		}
		b.WriteString(s.Text)
		b.WriteString("\n\n")
	}
	return strings.TrimSpace(b.String())
}

func (a Article) ToJSON() ([]byte, error) {
	return json.MarshalIndent(a, "", "  ")
}

func (a Article) SelectSections(slugs ...string) Article {
	if len(slugs) == 0 {
		return a
	}
	wanted := make(map[string]bool, len(slugs))
	for _, slug := range slugs {
		wanted[strings.TrimSpace(slug)] = true
	}
	out := Article{Title: a.Title, Sections: make([]Section, 0, len(slugs))}
	for _, s := range a.Sections {
		if wanted[s.Slug] {
			out.Sections = append(out.Sections, s)
		}
	}
	return out
}

func isTailSection(title string) bool {
	switch strings.ToLower(strings.TrimSpace(title)) {
	case "see also", "references", "external links", "notes", "further reading",
		"см. также", "примечания", "ссылки", "литература":
		return true
	default:
		return false
	}
}

func makeSlug(title string) string {
	if title == "" {
		return "lead"
	}
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func FinalizeArticle(title string, rawSections []Section) Article {
	sections := make([]Section, 0, len(rawSections))
	for i, sec := range rawSections {
		sec.Index = i
		sec.Slug = makeSlug(sec.Title)
		sec.Text = CleanWikitext(sec.Raw)
		sections = append(sections, sec)
	}
	return Article{
		Title:    title,
		Sections: sections,
	}
}

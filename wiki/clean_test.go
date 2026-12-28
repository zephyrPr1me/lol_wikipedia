package wiki

import (
	"strings"
	"testing"
)

func TestCleanWikitext(t *testing.T) {
	in := `{{Infobox person
| name = [[Jane Doe|Jane]]
| nested = {{lang|en|Hello}}
}}
'''Jane''' ''Doe'' was born<ref name="a">spam https://example.com</ref> in [[Paris]].
{{{1|param}}}[[File:Example.jpg|thumb|[[Caption|cap]]]][[Category:People]]<!-- comment -->
Visit [https://example.com site] &mdash; now.`
	want := "Jane Doe was born in Paris.\n\nVisit site — now."
	if got := CleanWikitext(in); got != want {
		t.Fatalf("CleanWikitext mismatch:\n got: %q\nwant: %q", got, want)
	}
}

func TestParseAndArticle(t *testing.T) {
	raw := `Lead with [[Link|label]] and '''bold'''.

== History ==
Born in 1990.<ref>src</ref>

== See also ==
* [[Other]]`
	sections := Parse(raw)
	if len(sections) != 3 {
		t.Fatalf("expected 3 sections, got %d", len(sections))
	}
	if sections[0].Slug != "lead" || sections[1].Slug != "history" || sections[2].Slug != "see-also" {
		t.Fatalf("unexpected slugs: %+v", sections)
	}
	article := FinalizeArticle("Test", sections)
	plain := article.PlainText(true)
	if strings.Contains(plain, "See also") || strings.Contains(plain, "Other") {
		t.Fatalf("tail section not skipped: %q", plain)
	}
	if !strings.Contains(plain, "## History\n\nBorn in 1990.") {
		t.Fatalf("unexpected plain text: %q", plain)
	}
	selected := article.SelectSections("history")
	if len(selected.Sections) != 1 || selected.Sections[0].Slug != "history" {
		t.Fatalf("unexpected selection: %+v", selected)
	}
}

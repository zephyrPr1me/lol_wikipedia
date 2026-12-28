# lol-wikipedia

Go CLI and library for fetching Wikipedia articles, splitting them into sections, and converting wikitext to clean text or JSON.

## Usage

```bash
go run . [flags] [article title]
```

Examples:

```bash
go run . Whistling
go run . -format json Whistling
go run . -skip-tail Whistling
go run . -format json -sections=lead,history Whistling
go run . -lang ru Кит
```

### Flags

| Flag | Default | Description |
|---|---|---|
| `-lang` | `en` | Wikipedia language code |
| `-format` | `text` | Output format: `text` or `json` |
| `-skip-tail` | `false` | Omit tail sections like `See also` and `References` |
| `-sections` | — | Comma-separated section slugs to include |

## JSON output

```json
{
  "title": "Whistling",
  "sections": [
    {
      "index": 0,
      "level": 0,
      "title": "",
      "slug": "lead",
      "raw": "{{Short description|...}}\n'''Whistling''' ...",
      "text": "Whistling, without the use of an artificial whistle, ..."
    }
  ]
}
```

- `slug` is a URL-friendly identifier; the lead section uses `lead`.
- `raw` is the section wikitext.
- `text` is the cleaned section text.

## Wikitext cleanup

`CleanWikitext` removes comments, `<ref>` tags, nested `{{...}}` templates, file/category links, HTML tags, and formatting quotes. It unwraps wiki links and external links, decodes HTML entities, and normalizes whitespace.

## Library

```go
client := wiki.New("en")
raw, err := client.Fetch(context.Background(), "Whistling")
if err != nil {
	panic(err)
}

article := wiki.FinalizeArticle("Whistling", wiki.Parse(raw))
fmt.Println(article.PlainText(true))
data, _ := article.ToJSON()
fmt.Println(string(data))
```

## Tests

```bash
go test ./...
```

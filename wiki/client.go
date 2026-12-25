package wiki

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	HTTP      *http.Client
	Lang      string
	UserAgent string
}

func New(lang string) *Client {
	return &Client{
		HTTP:      &http.Client{Timeout: 30 * time.Second},
		Lang:      lang,
		UserAgent: "go-wiki-parser/0.1 (https://example.com; you@example.com)",
	}
}

type apiError struct {
	Code string `json:"code"`
	Info string `json:"info"`
}

type apiResp struct {
	Query struct {
		Pages []struct {
			Title     string `json:"title"`
			Missing   bool   `json:"missing"`
			Revisions []struct {
				Slots struct {
					Main struct {
						Content string `json:"content"`
					} `json:"main"`
				} `json:"slots"`
			} `json:"revisions"`
		} `json:"pages"`
	} `json:"query"`
	Error *apiError `json:"error"`
}

// Fetch возвращает сырой викитекст страницы.
// Follows redirects (redirects=1). Возвращает ошибку, если страница не найдена.
func (c *Client) Fetch(ctx context.Context, title string) (string, error) {
	endpoint := fmt.Sprintf("https://%s.wikipedia.org/w/api.php", c.Lang)

	q := url.Values{}
	q.Set("action", "query")
	q.Set("prop", "revisions")
	q.Set("rvprop", "content")
	q.Set("rvslots", "main")
	q.Set("titles", title)
	q.Set("redirects", "1")
	q.Set("format", "json")
	q.Set("formatversion", "2")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", c.UserAgent)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("wikipedia api: %s", resp.Status)
	}

	var out apiResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("decode api response: %w", err)
	}
	if out.Error != nil {
		return "", fmt.Errorf("wikipedia api error: %s — %s", out.Error.Code, out.Error.Info)
	}
	if len(out.Query.Pages) == 0 {
		return "", fmt.Errorf("no page returned for %q", title)
	}

	p := out.Query.Pages[0]
	if p.Missing {
		return "", fmt.Errorf("page %q not found", title)
	}
	if len(p.Revisions) == 0 || p.Revisions[0].Slots.Main.Content == "" {
		return "", fmt.Errorf("page %q has no content", title)
	}

	return p.Revisions[0].Slots.Main.Content, nil
}

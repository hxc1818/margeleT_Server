package webpage

import (
	"context"
	"hash/fnv"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

var (
	reTitle   = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reMetaTag = regexp.MustCompile(`(?is)<meta\s+([^>]+)>`)
	reAttr    = regexp.MustCompile(`(?is)([a-zA-Z0-9_:-]+)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

// Fetch extracts OpenGraph / HTML metadata for urlStr and returns a *tl.WebPage (or *tl.WebPageEmpty on error).
func Fetch(ctx context.Context, rawURL string) tl.WebPageClass {
	rawURL = strings.TrimSpace(rawURL)
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		if strings.Contains(rawURL, ".") && !strings.ContainsAny(rawURL, " \t\n") {
			rawURL = "https://" + rawURL
		} else {
			return &tl.WebPageEmpty{Id: 0}
		}
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return &tl.WebPageEmpty{Id: 0}
	}

	h := fnv.New64a()
	_, _ = h.Write([]byte(rawURL))
	wpID := int64(h.Sum64() & 0x7fffffffffffffff)

	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(cctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return &tl.WebPageEmpty{Id: wpID, Url: tl.Ptr(rawURL)}
	}
	req.Header.Set("User-Agent", "TelegramBot (like TwitterBot)")

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return &tl.WebPageEmpty{Id: wpID, Url: tl.Ptr(rawURL)}
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return &tl.WebPageEmpty{Id: wpID, Url: tl.Ptr(rawURL)}
	}
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	body := string(bodyBytes)

	title := ""
	desc := ""
	siteName := u.Host

	if m := reTitle.FindStringSubmatch(body); len(m) >= 2 {
		title = cleanHTMLText(m[1])
	}
	for _, mm := range reMetaTag.FindAllStringSubmatch(body, -1) {
		attrs := parseAttrs(mm[1])
		prop := strings.ToLower(attrs["property"])
		if prop == "" {
			prop = strings.ToLower(attrs["name"])
		}
		content := cleanHTMLText(attrs["content"])
		if content == "" {
			continue
		}
		switch prop {
		case "og:title", "twitter:title":
			title = content
		case "og:description", "description", "twitter:description":
			desc = content
		case "og:site_name":
			siteName = content
		}
	}
	if title == "" {
		title = u.Host
	}

	return &tl.WebPage{
		Id:          wpID,
		Url:         rawURL,
		DisplayUrl:  u.Host + u.Path,
		Hash:        int32(wpID),
		Type:        tl.Ptr("article"),
		SiteName:    tl.Ptr(siteName),
		Title:       tl.Ptr(title),
		Description: tl.Ptr(desc),
	}
}

func parseAttrs(tag string) map[string]string {
	out := map[string]string{}
	for _, m := range reAttr.FindAllStringSubmatch(tag, -1) {
		k := strings.ToLower(m[1])
		v := m[2]
		if v == "" {
			v = m[3]
		}
		out[k] = v
	}
	return out
}

func cleanHTMLText(s string) string {
	s = html.UnescapeString(s)
	return strings.TrimSpace(strings.Join(strings.Fields(s), " "))
}

// ExtractFirstURL finds the first http/https URL inside text if any.
func ExtractFirstURL(text string) string {
	for _, tok := range strings.Fields(text) {
		if strings.HasPrefix(tok, "http://") || strings.HasPrefix(tok, "https://") {
			return strings.TrimRight(tok, ".,!?;:)>]\"'")
		}
	}
	return ""
}

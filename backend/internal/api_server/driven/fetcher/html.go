package fetcher

import (
	"io"
	"strings"

	"golang.org/x/net/html"
)

// skippedTags hold no visible text.
var skippedTags = map[string]bool{
	"script": true, "style": true, "noscript": true, "template": true,
	"svg": true, "iframe": true,
}

// htmlToText returns the visible text of the page plus its meta description,
// which many job boards fill even when the body is rendered by scripts.
// Nothing is executed.
func htmlToText(r io.Reader) string {
	var sb strings.Builder
	write := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		if sb.Len() > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(s)
	}

	z := html.NewTokenizer(r)
	skipDepth := 0
	for {
		switch z.Next() {
		case html.ErrorToken:
			return sb.String()
		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := z.TagName()
			tag := string(name)
			if tag == "meta" && hasAttr {
				if content := metaDescription(z); content != "" {
					write(content)
				}
				continue
			}
			if skippedTags[tag] {
				skipDepth++
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			if skippedTags[string(name)] && skipDepth > 0 {
				skipDepth--
			}
		case html.TextToken:
			if skipDepth == 0 {
				write(string(z.Text()))
			}
		}
	}
}

// metaDescription returns the content of a description or og:description
// meta tag.
func metaDescription(z *html.Tokenizer) string {
	var key, content string
	for {
		k, v, more := z.TagAttr()
		switch string(k) {
		case "name", "property":
			key = strings.ToLower(string(v))
		case "content":
			content = string(v)
		}
		if !more {
			break
		}
	}
	if key == "description" || key == "og:description" || key == "og:title" {
		return content
	}
	return ""
}

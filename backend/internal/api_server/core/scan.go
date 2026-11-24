package core

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	whitespaceRe = regexp.MustCompile(`\s+`)
	// urlRe finds links with a scheme.
	urlRe = regexp.MustCompile(`https?://[^\s<>"'()]+`)
	// bareDomainRe finds links without a scheme, e.g. outlier.ai/experts.
	bareDomainRe = regexp.MustCompile(`(?:^|[\s(<"'])((?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,24})(/[^\s<>"'()]*)?`)
	emailRe      = regexp.MustCompile(`[a-z0-9._%+\-]+@((?:[a-z0-9-]+\.)+[a-z]{2,24})`)
)

// normalize lowercases the text and collapses its whitespace.
func normalize(s string) string {
	return strings.TrimSpace(whitespaceRe.ReplaceAllString(strings.ToLower(s), " "))
}

// extracted holds what the scanner pulled out of the normalized input.
type extracted struct {
	// URLs are the links to fetch, with a scheme.
	URLs []string
	// Domains are the web domains of the links, without "www.".
	Domains []string
	// EmailDomains are the domains of the email addresses.
	EmailDomains []string
}

// extract finds the links, domains and email domains of the normalized text.
func extract(text string) extracted {
	var ex extracted
	seenURL := map[string]bool{}
	seenDomain := map[string]bool{}
	addDomain := func(host string) {
		host = strings.TrimPrefix(strings.TrimSuffix(host, "."), "www.")
		if host != "" && !seenDomain[host] {
			seenDomain[host] = true
			ex.Domains = append(ex.Domains, host)
		}
	}

	emailDomains := map[string]bool{}
	for _, m := range emailRe.FindAllStringSubmatch(text, -1) {
		if !emailDomains[m[1]] {
			emailDomains[m[1]] = true
			ex.EmailDomains = append(ex.EmailDomains, m[1])
		}
	}

	for _, raw := range urlRe.FindAllString(text, -1) {
		raw = strings.TrimRight(raw, ".,;:!?")
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" {
			continue
		}
		if !seenURL[raw] {
			seenURL[raw] = true
			ex.URLs = append(ex.URLs, raw)
		}
		addDomain(u.Hostname())
	}

	// a link pasted without a scheme, skipping the domains of the emails and
	// of the links found above
	withoutLinks := urlRe.ReplaceAllString(emailRe.ReplaceAllString(text, " "), " ")
	for _, m := range bareDomainRe.FindAllStringSubmatch(withoutLinks, -1) {
		host := m[1]
		if !looksLikeDomain(host) {
			continue
		}
		addDomain(host)
		raw := "https://" + host + strings.TrimRight(m[2], ".,;:!?")
		if !seenURL[raw] {
			seenURL[raw] = true
			ex.URLs = append(ex.URLs, raw)
		}
	}
	return ex
}

// looksLikeDomain rejects things like "e.g" or a version number that the
// bare-domain pattern also matches.
func looksLikeDomain(host string) bool {
	tld := host[strings.LastIndex(host, ".")+1:]
	if len(tld) < 2 {
		return false
	}
	for _, r := range tld {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return !strings.HasPrefix(host, "e.g")
}

// match is a red-flag phrase found in the text.
type match struct {
	Keyword Keyword
	// InInput is false when the phrase was found only on the fetched page.
	InInput bool
}

// containsPhrase reports whether the normalized text contains the phrase. A
// phrase is matched on word boundaries, so "deposit" doesn't match
// "deposited"; a phrase starting or ending with a symbol ("@gmail.com") is
// matched on that side as a substring.
func containsPhrase(text, phrase string) bool {
	if phrase == "" {
		return false
	}
	start := 0
	for {
		i := strings.Index(text[start:], phrase)
		if i < 0 {
			return false
		}
		i += start
		end := i + len(phrase)
		if boundaryBefore(text, i, phrase) && boundaryAfter(text, end, phrase) {
			return true
		}
		start = i + 1
	}
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func boundaryBefore(text string, i int, phrase string) bool {
	first, _ := utf8.DecodeRuneInString(phrase)
	if !isWordRune(first) || i == 0 {
		return true
	}
	prev, _ := utf8.DecodeLastRuneInString(text[:i])
	return !isWordRune(prev)
}

func boundaryAfter(text string, end int, phrase string) bool {
	last, _ := utf8.DecodeLastRuneInString(phrase)
	if !isWordRune(last) || end >= len(text) {
		return true
	}
	next, _ := utf8.DecodeRuneInString(text[end:])
	return !isWordRune(next)
}

// findKeywords returns the active phrases found in the input or the page,
// each once, highest weight first.
func findKeywords(input, page string, keywords []Keyword) []match {
	var found []match
	for _, k := range keywords {
		if !k.IsActive {
			continue
		}
		phrase := normalize(k.Phrase)
		inInput := containsPhrase(input, phrase)
		if inInput || containsPhrase(page, phrase) {
			found = append(found, match{Keyword: k, InInput: inInput})
		}
	}
	sort.SliceStable(found, func(i, j int) bool {
		return found[i].Keyword.EffectiveWeight() > found[j].Keyword.EffectiveWeight()
	})
	return found
}

// recognizePlatform returns the first platform whose domain, email domain,
// name or alias appears in the input.
func recognizePlatform(input string, ex extracted, platforms []Platform) *Platform {
	for i := range platforms {
		p := platforms[i]
		for _, d := range ex.Domains {
			if domainMatches(d, p.Domains) {
				return &p
			}
		}
		for _, d := range ex.EmailDomains {
			if domainMatches(d, p.EmailDomains) || domainMatches(d, p.Domains) {
				return &p
			}
		}
		names := append([]string{p.Name}, p.Aliases...)
		for _, n := range names {
			if containsPhrase(input, normalize(n)) {
				return &p
			}
		}
	}
	return nil
}

// domainMatches reports whether host is one of the domains or a subdomain of
// one.
func domainMatches(host string, domains []string) bool {
	for _, d := range domains {
		d = strings.ToLower(strings.TrimPrefix(d, "www."))
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

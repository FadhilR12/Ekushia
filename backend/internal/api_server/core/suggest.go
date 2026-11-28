package core

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Suggesting phrases from the reports (PRD, Phrases from reports). A
// suggestion is only stored as pending: no check looks for it until the team
// approves it, so a fake report can't make a phrase a red flag and a
// reporter's private text is never quoted in a result.
const (
	// maxSuggestWords is the longest phrase suggested, in words.
	maxSuggestWords = 3
	// minSuggestReporters is how many different reporters must have met the
	// phrase in bad reports; a single word, more often a common one, needs
	// minSuggestWordReporters.
	minSuggestReporters     = 2
	minSuggestWordReporters = 3
	// minSuggestWeight keeps the phrases that lean to bad reports: the
	// learned weight they would get.
	minSuggestWeight = 2.0
	// maxSuggestions caps the new suggestions of one run, so the team is
	// never flooded.
	maxSuggestions = 20
	// minSuggestRunes is the shortest single word suggested.
	minSuggestRunes = 4
)

// Suggestion is a phrase found in the counted reports, with the pattern the
// bad reports that contain it ticked most.
type Suggestion struct {
	Phrase    string
	Pattern   Pattern
	BadHits   int
	OtherHits int
	Weight    float64
}

// stopwords are the common Indonesian and English words a suggested phrase
// may not start or end with, and may not be on its own.
var stopwords = toSet(`
a an the and or but if of to in on at by for from with as is are was were be been being it its this that these
those you your yours we our us they them their he she his her i me my not no yes do does did done have has had
will would can could should may might must shall so than then there here what which who whom how when where
why all any each more most some such only own same very just also into out up down over under again about after
before am pm via per hi hello dear please thank thanks regards team
dan atau tapi tetapi jika kalau dari ke di pada oleh untuk dengan sebagai adalah ialah itu ini yang akan bisa
dapat harus sudah belum telah sedang tidak bukan ya juga saja hanya lagi sangat lebih paling kami kita kamu anda
saya aku dia mereka ia nya kak pak bu bapak ibu mas mbak halo hai terima kasih salam selamat silakan mohon apa
siapa kapan dimana mana bagaimana mengapa kenapa karena agar supaya sehingga setelah sebelum saat ketika jadi
ada para pun lah kah tersebut secara sama semua setiap banyak sedikit
`)

func toSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(words) {
		set[w] = true
	}
	return set
}

// words splits the text into lowercase words. A word with anything but
// letters (a number, an email, a link, a name with digits) becomes "", which
// breaks the phrases around it, so private data and links are never part of
// a suggestion.
func words(text string) []string {
	fields := strings.Fields(normalize(text))
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		w := strings.TrimFunc(f, func(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) })
		for _, r := range w {
			if !unicode.IsLetter(r) {
				w = ""
				break
			}
		}
		out = append(out, w)
	}
	return out
}

// phrasesOf returns the distinct phrases of one to maxSuggestWords words in
// the text that may be suggested.
func phrasesOf(text string, blocked map[string]bool) map[string]bool {
	ws := words(text)
	found := map[string]bool{}
	for i := range ws {
		for n := 1; n <= maxSuggestWords && i+n <= len(ws); n++ {
			gram := ws[i : i+n]
			if !suggestible(gram, blocked) {
				continue
			}
			found[strings.Join(gram, " ")] = true
		}
	}
	return found
}

func suggestible(gram []string, blocked map[string]bool) bool {
	for _, w := range gram {
		if w == "" || blocked[w] {
			return false
		}
	}
	if stopwords[gram[0]] || stopwords[gram[len(gram)-1]] {
		return false
	}
	return len(gram) > 1 || utf8.RuneCountInString(gram[0]) >= minSuggestRunes
}

// blockedWords are the words of the known platforms and of the platform
// names in the reports: a company's name is never suggested as a red flag.
func blockedWords(platforms []Platform, reports []Report) map[string]bool {
	blocked := map[string]bool{}
	add := func(name string) {
		for _, w := range words(name) {
			if utf8.RuneCountInString(w) >= minSuggestRunes && !stopwords[w] {
				blocked[w] = true
			}
		}
	}
	for _, p := range platforms {
		add(p.Name)
		for _, a := range p.Aliases {
			add(a)
		}
	}
	for _, r := range reports {
		add(r.PlatformName)
	}
	return blocked
}

// suggestPhrases finds the phrases of what members received (the vacancy
// text or recruiter message) that several reporters met in bad reports and
// that lean to bad reports, and that no keyword covers yet. The reports must
// come newest first, as for the weights.
func suggestPhrases(reports []Report, keywords []Keyword, platforms []Platform) []Suggestion {
	type tally struct {
		bad, other int
		reporters  map[string]bool
		patterns   map[Pattern]int
	}
	blocked := blockedWords(platforms, reports)
	tallies := map[string]*tally{}
	seen := map[string]bool{}
	for _, r := range reports {
		key := r.ReporterHash + "\n" + strings.ToLower(strings.TrimSpace(r.PlatformName))
		if seen[key] || r.ReceivedText == "" {
			continue
		}
		seen[key] = true
		bad := r.isBad()
		for phrase := range phrasesOf(r.ReceivedText, blocked) {
			t := tallies[phrase]
			if t == nil {
				t = &tally{reporters: map[string]bool{}, patterns: map[Pattern]int{}}
				tallies[phrase] = t
			}
			if !bad {
				t.other++
				continue
			}
			t.bad++
			t.reporters[r.ReporterHash] = true
			for _, p := range r.Patterns {
				t.patterns[p]++
			}
		}
	}

	var candidates []Suggestion
	for phrase, t := range tallies {
		w := learnedWeight(t.bad, t.other)
		need := minSuggestReporters
		if !strings.Contains(phrase, " ") {
			need = minSuggestWordReporters
		}
		if len(t.reporters) < need || w < minSuggestWeight {
			continue
		}
		if coveredBy(phrase, keywords) {
			continue
		}
		candidates = append(candidates, Suggestion{
			Phrase: phrase, Pattern: topPattern(t.patterns),
			BadHits: t.bad, OtherHits: t.other, Weight: w,
		})
	}
	// the most reported first; of phrases met as often, the one that reads
	// best as a red flag: "training fee" over "pay the training" and
	// "training"
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.BadHits != b.BadHits {
			return a.BadHits > b.BadHits
		}
		if a.OtherHits != b.OtherHits {
			return a.OtherHits < b.OtherHits
		}
		if ra, rb := shapeRank(a.Phrase), shapeRank(b.Phrase); ra != rb {
			return ra < rb
		}
		return a.Phrase < b.Phrase
	})

	// one phrase of each overlapping group: "biaya pendaftaran" and
	// "pendaftaran" are one red flag
	var chosen []Suggestion
	for _, c := range candidates {
		if len(chosen) == maxSuggestions {
			break
		}
		overlaps := false
		for _, o := range chosen {
			if containsPhrase(c.Phrase, o.Phrase) || containsPhrase(o.Phrase, c.Phrase) {
				overlaps = true
				break
			}
		}
		if !overlaps {
			chosen = append(chosen, c)
		}
	}
	return chosen
}

// shapeRank orders the phrases met as often: no common word inside first,
// then two words, three words, one word.
func shapeRank(phrase string) int {
	ws := strings.Fields(phrase)
	rank := map[int]int{2: 0, 3: 1, 1: 2}[len(ws)]
	for _, w := range ws {
		if stopwords[w] {
			return rank + 3
		}
	}
	return rank
}

// coveredBy reports whether a keyword already covers the phrase: the same
// phrase in any review state (a rejected one is never suggested again), or
// one that overlaps it and is still pending or approved.
func coveredBy(phrase string, keywords []Keyword) bool {
	for _, k := range keywords {
		kp := normalize(k.Phrase)
		if kp == phrase {
			return true
		}
		if k.Review != ReviewRejected && (containsPhrase(phrase, kp) || containsPhrase(kp, phrase)) {
			return true
		}
	}
	return false
}

// topPattern is the pattern ticked most, the first of Patterns on a tie, or
// empty when none was ticked.
func topPattern(counts map[Pattern]int) Pattern {
	var top Pattern
	best := 0
	for _, p := range Patterns {
		if counts[p] > best {
			top, best = p, counts[p]
		}
	}
	return top
}

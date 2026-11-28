package core

import (
	"math"
	"strings"
)

// maxWeight is the top of the weight range, 0 to 3.
const maxWeight = 3.0

// KeywordWeight is the weight of a phrase learned from the counted reports
// (PRD, Weight from frequency).
type KeywordWeight struct {
	ID        string
	BadHits   int
	OtherHits int
	Weight    float64
}

// isBad reports whether a report counts as bad for the weights: the member
// was not paid, or met at least one red-flag pattern.
func (r Report) isBad() bool {
	return r.Outcome == OutcomeNotPaid || len(r.Patterns) > 0
}

// text is what the phrases are matched against: what the member received,
// their story and the flag they wrote themselves.
func (r Report) text() string {
	return normalize(r.ReceivedText + "\n" + r.Story + "\n" + r.OtherFlag)
}

// learnedWeight is 3 * (bad + 1) / (bad + other + 2), rounded to 1 decimal.
// The Laplace smoothing keeps one report from swinging the weight.
func learnedWeight(bad, other int) float64 {
	w := maxWeight * float64(bad+1) / float64(bad+other+2)
	return math.Round(w*10) / 10
}

// computeWeights counts, for every keyword, the bad and the other reports
// whose text contains it, and learns its weight. The reports must come newest
// first: only the latest report of a reporter about a platform name counts. A
// keyword no report contains keeps its weight, so the starting weight from
// the seed stays until reports arrive.
func computeWeights(keywords []Keyword, reports []Report) []KeywordWeight {
	type counted struct {
		text string
		bad  bool
	}
	seen := map[string]bool{}
	var texts []counted
	for _, r := range reports {
		key := r.ReporterHash + "\n" + strings.ToLower(strings.TrimSpace(r.PlatformName))
		if seen[key] {
			continue
		}
		seen[key] = true
		texts = append(texts, counted{text: r.text(), bad: r.isBad()})
	}

	weights := make([]KeywordWeight, 0, len(keywords))
	for _, k := range keywords {
		phrase := normalize(k.Phrase)
		kw := KeywordWeight{ID: k.ID, Weight: k.Weight}
		for _, t := range texts {
			if !containsPhrase(t.text, phrase) {
				continue
			}
			if t.bad {
				kw.BadHits++
			} else {
				kw.OtherHits++
			}
		}
		if kw.BadHits+kw.OtherHits > 0 {
			kw.Weight = learnedWeight(kw.BadHits, kw.OtherHits)
		}
		weights = append(weights, kw)
	}
	return weights
}

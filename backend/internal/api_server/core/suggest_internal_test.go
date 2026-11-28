package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func phrasesOfSuggestions(s []Suggestion) []string {
	out := make([]string, 0, len(s))
	for _, x := range s {
		out = append(out, x.Phrase)
	}
	return out
}

func TestSuggestPhrases(t *testing.T) {
	msg := "Congratulations! Please pay the training fee of $25 to taskvora.example, contact hr@taskvora.example on WhatsApp 0812345678."
	reports := []Report{
		{ReporterHash: "a", PlatformName: "Taskvora", Outcome: OutcomeNotPaid, Patterns: []Pattern{PatternPayFirst}, ReceivedText: msg},
		{ReporterHash: "b", PlatformName: "Taskvora", Outcome: OutcomeStopped, Patterns: []Pattern{PatternPayFirst, PatternChatOnly}, ReceivedText: msg},
		// a paid report: "congratulations" leans to no side
		{ReporterHash: "c", PlatformName: "Outlier", Outcome: OutcomePaid, ReceivedText: "Congratulations, welcome aboard."},
	}
	keywords := []Keyword{{Phrase: "whatsapp only", Review: ReviewApproved}}

	got := suggestPhrases(reports, keywords, nil)

	require.NotEmpty(t, got)
	// "training fee" wins its overlapping group over "pay the training" and
	// "training"
	assert.Equal(t, Suggestion{Phrase: "training fee", Pattern: PatternPayFirst, BadHits: 2, Weight: 2.3}, got[0])
	ps := phrasesOfSuggestions(got)
	assert.NotContains(t, ps, "congratulations", "met in a paid report too")
	assert.NotContains(t, ps, "contact", "a single word needs three reporters")
	for _, p := range ps {
		assert.NotContains(t, p, "taskvora", "the company in the report is never a red flag")
		assert.NotContains(t, p, "0812", "numbers are never part of a phrase")
		assert.NotContains(t, p, "hr", "emails are never part of a phrase")
		assert.NotEqual(t, "whatsapp", p, "an approved keyword already covers it")
	}
}

func TestSuggestPhrasesNeedsTwoReporters(t *testing.T) {
	msg := "Pay the training fee first."
	reports := []Report{
		// one reporter about two platforms counts as one reporter
		{ReporterHash: "a", PlatformName: "One", Outcome: OutcomeNotPaid, ReceivedText: msg},
		{ReporterHash: "a", PlatformName: "Two", Outcome: OutcomeNotPaid, ReceivedText: msg},
	}
	assert.Empty(t, suggestPhrases(reports, nil, nil))
}

func TestSuggestPhrasesSkipsRejectedAndPlatforms(t *testing.T) {
	msg := "Join Mercor now, buy the starter pack today."
	reports := []Report{
		{ReporterHash: "a", PlatformName: "X", Outcome: OutcomeNotPaid, ReceivedText: msg},
		{ReporterHash: "b", PlatformName: "Y", Outcome: OutcomeNotPaid, ReceivedText: msg},
	}
	keywords := []Keyword{{Phrase: "starter pack", Review: ReviewRejected}}
	platforms := []Platform{{Name: "Mercor"}}

	ps := phrasesOfSuggestions(suggestPhrases(reports, keywords, platforms))

	assert.NotContains(t, ps, "starter pack", "a rejected phrase is never suggested again")
	// an overlap with a rejected phrase may still be suggested
	assert.Contains(t, ps, "buy the starter")
	for _, p := range ps {
		assert.NotContains(t, p, "mercor")
	}
}

func TestWordsBreakOnPrivateData(t *testing.T) {
	assert.Equal(t, []string{"call", "", "or", "mail", "", "now"},
		words("Call 0812-3456 or mail a.b@x.example now!"))
}

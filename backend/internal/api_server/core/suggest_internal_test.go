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
	// "training fee" wins its overlapping group
	assert.Equal(t, Suggestion{Phrase: "training fee", Pattern: PatternPayFirst, BadHits: 2, Weight: 2.3}, got[0])
	ps := phrasesOfSuggestions(got)
	for _, p := range ps {
		assert.Contains(t, p, " ", "a single word is never suggested")
		assert.NotContains(t, p, "whatsapp", "a capitalized word inside a sentence is a name")
	}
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
	msg := "join mercor now, buy starter pack today."
	reports := []Report{
		{ReporterHash: "a", PlatformName: "X", Outcome: OutcomeNotPaid, ReceivedText: msg},
		{ReporterHash: "b", PlatformName: "Y", Outcome: OutcomeNotPaid, ReceivedText: msg},
	}
	keywords := []Keyword{{Phrase: "starter pack", Review: ReviewRejected}}
	platforms := []Platform{{Name: "Mercor"}}

	ps := phrasesOfSuggestions(suggestPhrases(reports, keywords, platforms))

	assert.NotContains(t, ps, "starter pack", "a rejected phrase is never suggested again")
	// an overlap with a rejected phrase may still be suggested
	assert.Contains(t, ps, "buy starter")
	for _, p := range ps {
		assert.NotContains(t, p, "mercor")
	}
}

func TestWordsBreakOnPrivateData(t *testing.T) {
	assert.Equal(t, []string{"call", "", "or", "mail", "", "now"},
		words("Call 0812-3456 or mail a.b@x.example now!"))
	// a name inside a sentence breaks; a sentence's first word and a word in
	// capitals stay
	assert.Equal(t, []string{"contact", "", "on", "", "today", "urgent", "pay", "now"},
		words("Contact Budi on WhatsApp today. URGENT pay now"))
}

func TestSuggestPhrasesSkipsFragments(t *testing.T) {
	msg := "You must pay the onboarding fee and the processing fee."
	reports := []Report{
		{ReporterHash: "a", PlatformName: "X", Outcome: OutcomeNotPaid, ReceivedText: msg},
		{ReporterHash: "b", PlatformName: "Y", Outcome: OutcomeNotPaid, ReceivedText: msg},
	}
	ps := phrasesOfSuggestions(suggestPhrases(reports, nil, nil))
	assert.ElementsMatch(t, []string{"onboarding fee", "processing fee"}, ps)
}

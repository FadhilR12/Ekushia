package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLearnedWeight(t *testing.T) {
	cases := []struct {
		name       string
		bad, other int
		want       float64
	}{
		{"no reports", 0, 0, 1.5},
		{"one bad report", 1, 0, 2},
		{"one paid report", 0, 1, 1},
		{"PRD example, 13 bad and 2 other", 13, 2, 2.5},
		{"common in paid reports", 1, 20, 0.3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, learnedWeight(c.bad, c.other))
		})
	}
}

func TestComputeWeights(t *testing.T) {
	keywords := []Keyword{
		{ID: "fee", Phrase: "registration fee", Weight: 3},
		{ID: "deposit", Phrase: "deposit", Weight: 2},
		{ID: "telegram", Phrase: "Telegram", Weight: 2, IsActive: false},
	}
	// newest first, as the storage returns them
	reports := []Report{
		// matched in the story, bad by outcome
		{ReporterHash: "a", PlatformName: "Acme", Outcome: OutcomeNotPaid, Story: "They asked a Registration Fee first."},
		// an older report of the same reporter about the same platform name,
		// written differently: not counted
		{ReporterHash: "a", PlatformName: " acme ", Outcome: OutcomeNotPaid, ReceivedText: "registration fee"},
		// the same reporter about another platform counts; bad by pattern
		{ReporterHash: "a", PlatformName: "Other", Outcome: OutcomePaid, Patterns: []Pattern{PatternChatOnly}, ReceivedText: "chat on telegram"},
		// a paid report, matched in other_flag; "deposited" is no "deposit"
		{ReporterHash: "b", PlatformName: "Acme", Outcome: OutcomePaid, OtherFlag: "registration fee refunded", Story: "Salary deposited on time."},
	}

	got := computeWeights(keywords, reports)

	assert.Equal(t, []KeywordWeight{
		{ID: "fee", BadHits: 1, OtherHits: 1, Weight: 1.5},
		// no report contains it: the seed weight stays
		{ID: "deposit", Weight: 2},
		// inactive keywords are learned too
		{ID: "telegram", BadHits: 1, Weight: 2},
	}, got)
}

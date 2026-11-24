package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtract(t *testing.T) {
	ex := extract(normalize("Lihat https://Outlier.ai/experts. atau www.toptal.com/jobs, email hr@gmail.com, e.g contoh v1.2"))
	assert.Equal(t, []string{"https://outlier.ai/experts", "https://www.toptal.com/jobs"}, ex.URLs)
	assert.Equal(t, []string{"outlier.ai", "toptal.com"}, ex.Domains)
	assert.Equal(t, []string{"gmail.com"}, ex.EmailDomains)

	bare := extract(normalize("outlier.ai/experts"))
	assert.Equal(t, []string{"https://outlier.ai/experts"}, bare.URLs)
}

func TestContainsPhrase(t *testing.T) {
	cases := []struct {
		text, phrase string
		want         bool
	}{
		{"please pay a deposit first", "deposit", true},
		{"the salary is deposited monthly", "deposit", false},
		{"contact us on telegram.", "telegram", true},
		{"email hr@gmail.com today", "@gmail.com", true},
		{"bayar biaya pendaftaran rp150.000", "biaya pendaftaran", true},
		{"joki akun", "joki", true},
		{"jokinya", "joki", false},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, containsPhrase(c.text, c.phrase), "%q in %q", c.phrase, c.text)
	}
}

func TestRecognizePlatform(t *testing.T) {
	platforms := []Platform{
		{ID: "o", Name: "Outlier", Domains: []string{"outlier.ai"}, EmailDomains: []string{"outlier.ai"}},
		{ID: "t", Name: "Toptal", Domains: []string{"toptal.com"}},
	}
	in := normalize("apply at app.outlier.ai/login")
	assert.Equal(t, "o", recognizePlatform(in, extract(in), platforms).ID)

	in = normalize("A recruiter from Toptal emailed me")
	assert.Equal(t, "t", recognizePlatform(in, extract(in), platforms).ID)

	in = normalize("notoutlier.ai is not it")
	assert.Nil(t, recognizePlatform(in, extract(in), platforms))
}

func TestScoreAndTier(t *testing.T) {
	kw := func(phrase string, p Pattern, w float64) match {
		return match{Keyword: Keyword{Phrase: phrase, Pattern: p, Weight: w, IsActive: true}, InInput: true}
	}

	// PRD worked example 1: 2.4 + 1.8 = 4.2 → caution
	found := []match{kw("biaya pendaftaran", PatternPayFirst, 2.4), kw("via telegram", PatternChatOnly, 1.8)}
	assert.InDelta(t, 4.2, score(found, nil), 0.001)
	assert.Equal(t, TierCaution, decideTier(score(found, nil), nil))

	// PRD worked example 2: 12 Outlier reports, 8 paid, 3 not paid → positive
	stats := &ReportStats{Paid: 8, NotPaid: 3, InProcess: 1}
	assert.InDelta(t, -0.83, score(nil, stats), 0.01)
	assert.Equal(t, TierPositive, decideTier(score(nil, stats), stats))

	// PRD worked example 3: unknown company, no keyword → mixed
	assert.Equal(t, TierMixed, decideTier(score(nil, nil), nil))

	// too few reports: no community term, never positive
	few := &ReportStats{Paid: 2}
	assert.Equal(t, 0.0, score(nil, few))
	assert.Equal(t, TierMixed, decideTier(0, few))

	// every phrase found counts, also two of one pattern
	both := []match{kw("telegram", PatternChatOnly, 2), kw("interview via telegram", PatternChatOnly, 2)}
	assert.Equal(t, 4.0, score(both, nil))

	// the team's override wins
	override := match{Keyword: Keyword{Pattern: PatternPayFirst, Weight: 1.5, WeightOverride: 3, IsActive: true}}
	assert.Equal(t, TierCaution, decideTier(score([]match{override}, nil), nil))
}

func TestFindKeywordsInputAndPage(t *testing.T) {
	keywords := []Keyword{
		{Phrase: "registration fee", Pattern: PatternPayFirst, Weight: 1.5, IsActive: true},
		{Phrase: "telegram", Pattern: PatternChatOnly, Weight: 2, IsActive: true},
		{Phrase: "joki", Pattern: PatternSoldAccount, Weight: 1.5, IsActive: false},
	}
	found := findKeywords("pay the registration fee", "contact us on telegram, joki", keywords)
	assert.Len(t, found, 2)
	assert.Equal(t, "telegram", found[0].Keyword.Phrase) // highest weight first
	assert.False(t, found[0].InInput)
	assert.True(t, found[1].InInput)
}

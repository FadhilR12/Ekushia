package command

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readSeed(t *testing.T) seedFile {
	var f seedFile
	require.NoError(t, json.Unmarshal(seedJSON, &f))
	return f
}

func TestSeedKeywordsAreClean(t *testing.T) {
	f := readSeed(t)
	seen := map[string]string{}
	for _, g := range f.Keywords {
		assert.Contains(t, core.Patterns, core.Pattern(g.Pattern), "unknown pattern %q", g.Pattern)
		assert.True(t, g.Weight > 0 && g.Weight <= 3, "weight %v of %q out of (0, 3]", g.Weight, g.Pattern)
		assert.NotEmpty(t, g.Source)
		for _, p := range g.Phrases {
			assert.Equal(t, strings.ToLower(strings.TrimSpace(p)), p, "phrase %q is not lowercase and trimmed", p)
			assert.False(t, strings.ContainsAny(p, "[]()/"), "phrase %q holds a placeholder or alternatives", p)
			if prev, ok := seen[p]; ok {
				t.Errorf("phrase %q is in %q and %q", p, prev, g.Pattern)
			}
			seen[p] = g.Pattern
		}
	}
	// every pattern has phrases
	for _, p := range core.Patterns {
		assert.True(t, slices.ContainsFunc(f.Keywords, func(g struct {
			Pattern string   `json:"pattern"`
			Weight  float64  `json:"weight"`
			Source  string   `json:"source"`
			Phrases []string `json:"phrases"`
		}) bool {
			return g.Pattern == string(p)
		}), "pattern %q has no phrases", p)
	}
}

// seedStorage serves the seed phrases, with no platform and no report.
type seedStorage struct {
	keywords []core.Keyword
}

func (s seedStorage) ListActiveKeywords(context.Context) ([]core.Keyword, error) {
	return s.keywords, nil
}
func (s seedStorage) ListPlatforms(context.Context) ([]core.Platform, error) { return nil, nil }
func (s seedStorage) GetReportStats(context.Context, string, time.Time) (core.ReportStats, error) {
	return core.ReportStats{}, nil
}
func (s seedStorage) IncrementCheckStat(context.Context, string, core.Tier) error { return nil }
func (s seedStorage) CreateReport(context.Context, core.Report) error             { return nil }
func (s seedStorage) ClearContactsBefore(context.Context, time.Time) (int, error) {
	return 0, nil
}
func (s seedStorage) ListKeywords(context.Context) ([]core.Keyword, error)      { return s.keywords, nil }
func (s seedStorage) ListCountedReports(context.Context) ([]core.Report, error) { return nil, nil }
func (s seedStorage) UpdateKeywordWeights(context.Context, []core.KeywordWeight, time.Time) error {
	return nil
}
func (s seedStorage) CreateSuggestions(context.Context, []core.Suggestion) error { return nil }

type noFetch struct{}

func (noFetch) Fetch(context.Context, string) (string, error) { return "", nil }

func newSeedService(t *testing.T) core.Service {
	var keywords []core.Keyword
	for _, g := range readSeed(t).Keywords {
		for _, p := range g.Phrases {
			keywords = append(keywords, core.Keyword{Phrase: p, Pattern: core.Pattern(g.Pattern), Weight: g.Weight, IsActive: true})
		}
	}
	svc, err := core.NewService(core.ServiceConfig{Storage: seedStorage{keywords}, PageFetcher: noFetch{}, ReporterSalt: "test"})
	require.NoError(t, err)
	return svc
}

func check(t *testing.T, svc core.Service, input string) core.Tier {
	res, err := svc.Check(context.Background(), core.CheckRequest{Input: input})
	require.NoError(t, err)
	return res.Tier
}

// Ordinary vacancies must not be told to stop.
func TestSeedNoCautionOnOrdinaryVacancies(t *testing.T) {
	svc := newSeedService(t)
	vacancies := []string{
		`Senior Backend Engineer (Go), fully remote across APAC. You will design APIs, review pull requests and
		improve query and data optimization in our PostgreSQL stack. Interviews: a 30-minute video call with the
		hiring manager, a take-home exercise in your own repo, then a panel on Google Meet. Salary USD 4,000-6,000
		per month, paid via Deel. Apply on our careers page.`,
		`Frontend Developer (React/Svelte) - Remote Indonesia. Tanggung jawab: membangun dashboard, menulis test,
		dan berkolaborasi dengan tim desain. Kualifikasi: 2 tahun pengalaman, paham TypeScript. Proses rekrutmen:
		screening HR, tes teknis, wawancara user via Zoom. Kirim CV ke careers@company.co.id.`,
		`We are hiring a Customer Support Specialist. Full-time, remote, async-first team. Requirements: excellent
		English, 1+ year in SaaS support. Benefits: health insurance, learning budget, laptop provided by the company.`,
		`Data Annotator (part-time, remote). Annotate text for AI training on our platform. Pay is hourly,
		sent weekly via PayPal. Run npm install only if you take the optional coding track.`,
	}
	for _, v := range vacancies {
		assert.NotEqual(t, core.TierCaution, check(t, svc, v), "ordinary vacancy flagged:\n%s", v)
	}
}

// One clear message from each critical category is told to stop.
func TestSeedCautionOnCriticalPatterns(t *testing.T) {
	svc := newSeedService(t)
	messages := []string{
		"Halo kak, kerja paruh waktu dari HP. Setiap misi dapat komisi per tugas, isi saldo dulu untuk lanjut ya.",
		"Congratulations! We will send you a check to purchase equipment from our approved vendor.",
		"Your role: receive and forward payments to our clients and keep 10% as your commission.",
		"For the technical round, clone this repo and run it on your machine, then fix the failing test.",
		"Please pay a registration fee of $25 to start your onboarding.",
		"Sewa rekening kamu untuk terima transfer lalu teruskan ke admin, komisi dari setiap transfer.",
	}
	for _, m := range messages {
		assert.Equal(t, core.TierCaution, check(t, svc, m), "message not flagged:\n%s", m)
	}
}

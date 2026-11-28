package pocketbase_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	pbstorage "github.com/ghazlabs/ekushia/backend/internal/api_server/driven/storage/pocketbase"
	_ "github.com/ghazlabs/ekushia/backend/internal/api_server/driver/migrations"
	"github.com/pocketbase/dbx"
	pbcore "github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newStorage(t *testing.T) (*pbstorage.Storage, *tests.TestApp) {
	app, err := tests.NewTestApp(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(app.Cleanup)

	s, err := pbstorage.NewStorage(pbstorage.StorageConfig{App: app})
	require.NoError(t, err)
	return s, app
}

func save(t *testing.T, app pbcore.App, collection string, fields map[string]any) *pbcore.Record {
	c, err := app.FindCollectionByNameOrId(collection)
	require.NoError(t, err)
	r := pbcore.NewRecord(c)
	for k, v := range fields {
		r.Set(k, v)
	}
	require.NoError(t, app.Save(r))
	return r
}

func TestListActiveKeywords(t *testing.T) {
	s, app := newStorage(t)
	save(t, app, "keywords", map[string]any{"phrase": "telegram", "pattern": "chat_only", "weight": 1.5, "weight_override": 2.5, "is_active": true, "review": "approved"})
	save(t, app, "keywords", map[string]any{"phrase": "joki", "pattern": "sold_account", "weight": 1.5, "is_active": false, "review": "approved"})
	// a suggestion waiting for the team is never looked for
	save(t, app, "keywords", map[string]any{"phrase": "training fee", "pattern": "pay_first", "weight": 2.5, "is_active": true, "review": "pending"})

	got, err := s.ListActiveKeywords(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "telegram", got[0].Phrase)
	assert.Equal(t, core.PatternChatOnly, got[0].Pattern)
	assert.Equal(t, 2.5, got[0].EffectiveWeight())
}

func TestListPlatforms(t *testing.T) {
	s, app := newStorage(t)
	save(t, app, "platforms", map[string]any{"name": "Outlier", "aliases": []string{"outlier ai"}, "domains": []string{"outlier.ai"}, "email_domains": []string{"outlier.ai"}})

	got, err := s.ListPlatforms(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Outlier", got[0].Name)
	assert.Equal(t, []string{"outlier.ai"}, got[0].Domains)
	assert.Equal(t, []string{"outlier ai"}, got[0].Aliases)
}

func TestGetReportStatsCountsOneReportPerReporter(t *testing.T) {
	s, app := newStorage(t)
	p := save(t, app, "platforms", map[string]any{"name": "Outlier"})
	report := func(reporter, outcome string, counted bool) {
		save(t, app, "reports", map[string]any{
			"platform_name": "Outlier", "platform": p.Id, "outcome": outcome,
			"story":   "Cerita yang cukup panjang untuk lolos validasi tiga puluh karakter.",
			"consent": true, "reporter_hash": reporter, "is_counted": counted,
		})
	}
	report("a", "paid", true)
	report("b", "not_paid", true)
	report("c", "in_process", false) // not counted
	report("a", "stopped", true)     // a's latest report wins

	since := time.Now().Add(-core.ReportWindow)
	got, err := s.GetReportStats(context.Background(), p.Id, since)
	require.NoError(t, err)
	assert.Equal(t, core.ReportStats{NotPaid: 1, Stopped: 1}, got)

	// a report older than the window is left out
	old := save(t, app, "reports", map[string]any{
		"platform_name": "Outlier", "platform": p.Id, "outcome": "paid",
		"story":   "Cerita lama yang cukup panjang untuk lolos validasi tiga puluh karakter.",
		"consent": true, "reporter_hash": "d", "is_counted": true,
	})
	_, err = app.DB().NewQuery("UPDATE reports SET created = {:c} WHERE id = {:id}").
		Bind(dbx.Params{"c": "2024-01-01 00:00:00.000Z", "id": old.Id}).Execute()
	require.NoError(t, err)
	got, err = s.GetReportStats(context.Background(), p.Id, since)
	require.NoError(t, err)
	assert.Equal(t, core.ReportStats{NotPaid: 1, Stopped: 1}, got)
}

func TestIncrementCheckStat(t *testing.T) {
	s, app := newStorage(t)
	ctx := context.Background()
	require.NoError(t, s.IncrementCheckStat(ctx, "2026-11-24", core.TierCaution))
	require.NoError(t, s.IncrementCheckStat(ctx, "2026-11-24", core.TierCaution))
	require.NoError(t, s.IncrementCheckStat(ctx, "2026-11-24", core.TierMixed))

	r, err := app.FindFirstRecordByFilter("check_stats", "day = '2026-11-24' && tier = 'caution'")
	require.NoError(t, err)
	assert.Equal(t, 2, r.GetInt("count"))
	r, err = app.FindFirstRecordByFilter("check_stats", "day = '2026-11-24' && tier = 'mixed'")
	require.NoError(t, err)
	assert.Equal(t, 1, r.GetInt("count"))
}

func TestCreateReport(t *testing.T) {
	s, app := newStorage(t)
	p := save(t, app, "platforms", map[string]any{core.FieldName: "Outlier"})

	err := s.CreateReport(context.Background(), core.Report{
		PlatformName: "Outlier",
		PlatformID:   p.Id,
		Outcome:      core.OutcomeNotPaid,
		Patterns:     []core.Pattern{core.PatternPayFirst, core.PatternChatOnly},
		OtherFlag:    "diminta mengajak teman",
		Story:        "Saya diminta membayar biaya pelatihan sebelum mulai bekerja.",
		Contact:      "a@example.com",
		ReporterHash: "abc",
		IsCounted:    true,
	})
	require.NoError(t, err)

	records, err := app.FindAllRecords("reports")
	require.NoError(t, err)
	require.Len(t, records, 1)
	r := records[0]
	assert.Equal(t, p.Id, r.GetString(core.FieldPlatform))
	assert.Equal(t, []string{"pay_first", "chat_only"}, r.GetStringSlice(core.FieldPatterns))
	assert.Equal(t, "diminta mengajak teman", r.GetString(core.FieldOtherFlag))
	assert.True(t, r.GetBool(core.FieldConsent))
	assert.True(t, r.GetBool(core.FieldIsCounted))
}

func TestClearContactsBefore(t *testing.T) {
	s, app := newStorage(t)
	report := func(contact string) *pbcore.Record {
		return save(t, app, "reports", map[string]any{
			core.FieldPlatformName: "Outlier", core.FieldOutcome: "paid", core.FieldConsent: true,
			core.FieldStory: strings.Repeat("a", 30), core.FieldContact: contact, core.FieldReporterHash: "h",
		})
	}
	old, recent, empty := report("old@example.com"), report("new@example.com"), report("")
	_, err := app.DB().NewQuery("UPDATE reports SET created = {:c} WHERE id IN ({:a}, {:b})").
		Bind(dbx.Params{"c": "2026-01-01 00:00:00.000Z", "a": old.Id, "b": empty.Id}).Execute()
	require.NoError(t, err)

	n, err := s.ClearContactsBefore(context.Background(), time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	get := func(id string) string {
		r, err := app.FindRecordById("reports", id)
		require.NoError(t, err)
		return r.GetString(core.FieldContact)
	}
	assert.Empty(t, get(old.Id))
	assert.Equal(t, "new@example.com", get(recent.Id))
}

func TestListKeywordsIncludesInactive(t *testing.T) {
	s, app := newStorage(t)
	save(t, app, "keywords", map[string]any{"phrase": "telegram", "pattern": "chat_only", "weight": 2, "is_active": true})
	save(t, app, "keywords", map[string]any{"phrase": "joki", "pattern": "sold_account", "weight": 2, "is_active": false})

	got, err := s.ListKeywords(context.Background())
	require.NoError(t, err)
	assert.Len(t, got, 2)
}

func TestListCountedReportsNewestFirst(t *testing.T) {
	s, app := newStorage(t)
	report := func(story string, counted bool) *pbcore.Record {
		return save(t, app, "reports", map[string]any{
			core.FieldPlatformName: "Acme", core.FieldOutcome: "not_paid", core.FieldConsent: true,
			core.FieldStory: story + strings.Repeat(".", 30), core.FieldReporterHash: "h",
			core.FieldPatterns: []string{"pay_first"}, core.FieldIsCounted: counted,
		})
	}
	older := report("older", true)
	report("newer", true)
	report("spam", false)
	_, err := app.DB().NewQuery("UPDATE reports SET created = {:c} WHERE id = {:id}").
		Bind(dbx.Params{"c": "2026-01-01 00:00:00.000Z", "id": older.Id}).Execute()
	require.NoError(t, err)

	got, err := s.ListCountedReports(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.True(t, strings.HasPrefix(got[0].Story, "newer"))
	assert.True(t, strings.HasPrefix(got[1].Story, "older"))
	assert.Equal(t, []core.Pattern{core.PatternPayFirst}, got[0].Patterns)
	assert.Equal(t, core.OutcomeNotPaid, got[0].Outcome)
}

func TestUpdateKeywordWeights(t *testing.T) {
	s, app := newStorage(t)
	k := save(t, app, "keywords", map[string]any{"phrase": "telegram", "pattern": "chat_only", "weight": 2, "weight_override": 1, "is_active": true})
	at := time.Date(2026, 11, 28, 3, 0, 0, 0, time.UTC)

	err := s.UpdateKeywordWeights(context.Background(), []core.KeywordWeight{
		{ID: k.Id, BadHits: 13, OtherHits: 2, Weight: 2.5},
	}, at)
	require.NoError(t, err)

	r, err := app.FindRecordById("keywords", k.Id)
	require.NoError(t, err)
	assert.Equal(t, 13, r.GetInt(core.FieldBadHits))
	assert.Equal(t, 2, r.GetInt(core.FieldOtherHits))
	assert.Equal(t, 2.5, r.GetFloat(core.FieldWeight))
	// the team's override is left alone
	assert.Equal(t, 1.0, r.GetFloat(core.FieldWeightOverride))
	assert.Equal(t, at, r.GetDateTime(core.FieldWeightsUpdated).Time())
}

func TestCreateSuggestions(t *testing.T) {
	s, app := newStorage(t)

	err := s.CreateSuggestions(context.Background(), []core.Suggestion{
		{Phrase: "training fee", Pattern: core.PatternPayFirst, BadHits: 2, Weight: 2.3},
		// a suggestion whose reports ticked no pattern
		{Phrase: "starter pack", BadHits: 3, OtherHits: 1, Weight: 2.3},
	})
	require.NoError(t, err)

	r, err := app.FindFirstRecordByData("keywords", core.FieldPhrase, "training fee")
	require.NoError(t, err)
	assert.Equal(t, "pending", r.GetString(core.FieldReview))
	assert.Equal(t, "pay_first", r.GetString(core.FieldPattern))
	assert.Equal(t, 2, r.GetInt(core.FieldBadHits))
	assert.True(t, r.GetBool(core.FieldIsActive))
	r, err = app.FindFirstRecordByData("keywords", core.FieldPhrase, "starter pack")
	require.NoError(t, err)
	assert.Empty(t, r.GetString(core.FieldPattern))

	got, err := s.ListKeywords(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, core.ReviewPending, got[0].Review)
}

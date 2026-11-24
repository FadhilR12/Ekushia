package pocketbase_test

import (
	"context"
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
	save(t, app, "keywords", map[string]any{"phrase": "telegram", "pattern": "chat_only", "weight": 1.5, "weight_override": 2.5, "is_active": true})
	save(t, app, "keywords", map[string]any{"phrase": "joki", "pattern": "sold_account", "weight": 1.5, "is_active": false})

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
			"story": "Cerita yang cukup panjang untuk lolos validasi tiga puluh karakter.",
			"consent": true, "reporter_hash": reporter, "is_counted": counted,
		})
	}
	report("a", "paid", true)
	report("b", "not_paid", true)
	report("c", "in_process", false) // not counted
	report("a", "stopped", true)      // a's latest report wins

	since := time.Now().Add(-core.ReportWindow)
	got, err := s.GetReportStats(context.Background(), p.Id, since)
	require.NoError(t, err)
	assert.Equal(t, core.ReportStats{NotPaid: 1, Stopped: 1}, got)

	// a report older than the window is left out
	old := save(t, app, "reports", map[string]any{
		"platform_name": "Outlier", "platform": p.Id, "outcome": "paid",
		"story": "Cerita lama yang cukup panjang untuk lolos validasi tiga puluh karakter.",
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

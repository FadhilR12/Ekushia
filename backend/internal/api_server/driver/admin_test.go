package driver

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	pbstorage "github.com/ghazlabs/ekushia/backend/internal/api_server/driven/storage/pocketbase"
	_ "github.com/ghazlabs/ekushia/backend/internal/api_server/driver/migrations"
	pbcore "github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type noFetch struct{}

func (noFetch) Fetch(context.Context, string) (string, error) {
	return "", errors.New("not in tests")
}

// fixture is a test app with the routes and hooks bound, one admin, one
// keyword and one counted report that contains it.
type fixture struct {
	adminToken string
	keywordID  string
	pendingID  string
	reportID   string
}

func newAdminApp(t testing.TB, f *fixture) *tests.TestApp {
	app, err := tests.NewTestApp(t.TempDir())
	require.NoError(t, err)

	storage, err := pbstorage.NewStorage(pbstorage.StorageConfig{App: app})
	require.NoError(t, err)
	svc, err := core.NewService(core.ServiceConfig{Storage: storage, PageFetcher: noFetch{}, ReporterSalt: "test"})
	require.NoError(t, err)
	(&API{APIConfig: APIConfig{Service: svc}}).bind(app)

	save := func(collection string, fields map[string]any) *pbcore.Record {
		c, err := app.FindCollectionByNameOrId(collection)
		require.NoError(t, err)
		r := pbcore.NewRecord(c)
		r.Load(fields)
		require.NoError(t, app.Save(r))
		return r
	}
	admin := save(collectionAdmins, map[string]any{"email": "admin@ekushia.example", "password": "secret-pass-123", "verified": true})
	f.adminToken, err = admin.NewAuthToken()
	require.NoError(t, err)
	f.keywordID = save(collectionKeywords, map[string]any{
		"phrase": "registration fee", "pattern": "pay_first", "weight": 3, "is_active": true, "review": "approved",
	}).Id
	f.pendingID = save(collectionKeywords, map[string]any{
		"phrase": "starter kit", "weight": 2, "is_active": true, "review": "pending",
	}).Id
	f.reportID = save(collectionReports, map[string]any{
		"platform_name": "Acme", "outcome": "not_paid", "consent": true, "reporter_hash": "h",
		"story": "They asked a registration fee before the first task.", "is_counted": true,
		"contact": "member@example.com",
	}).Id
	return app
}

func keyword(t testing.TB, app pbcore.App, id string) *pbcore.Record {
	r, err := app.FindRecordById(collectionKeywords, id)
	require.NoError(t, err)
	return r
}

// run runs the scenario on a fresh fixture app. {report} and {keyword} in the
// URL become the fixture's record ids; asAdmin sends the admin's token.
func run(t *testing.T, s tests.ApiScenario, asAdmin bool, after func(t testing.TB, app *tests.TestApp, f fixture)) {
	var f fixture
	s.TestAppFactory = func(t testing.TB) *tests.TestApp {
		app := newAdminApp(t, &f)
		s.URL = strings.NewReplacer("{report}", f.reportID, "{keyword}", f.keywordID, "{pending}", f.pendingID).Replace(s.URL)
		if asAdmin {
			s.Headers = map[string]string{"Authorization": f.adminToken}
		}
		return app
	}
	if after != nil {
		s.AfterTestFunc = func(t testing.TB, app *tests.TestApp, res *http.Response) { after(t, app, f) }
	}
	s.Test(t)
}

func TestAdminAccess(t *testing.T) {
	run(t, tests.ApiScenario{
		Name:            "anonymous sees no reports",
		Method:          http.MethodGet,
		URL:             "/api/collections/reports/records",
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"totalItems":0`},
	}, false, nil)
	run(t, tests.ApiScenario{
		Name:            "an admin lists reports with the contact",
		Method:          http.MethodGet,
		URL:             "/api/collections/reports/records",
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"totalItems":1`, `"contact":"member@example.com"`},
	}, true, nil)
	run(t, tests.ApiScenario{
		Name:            "an admin can't create a report through the record API",
		Method:          http.MethodPost,
		URL:             "/api/collections/reports/records",
		Body:            strings.NewReader(`{"platform_name":"Acme"}`),
		ExpectedStatus:  http.StatusForbidden,
		ExpectedContent: []string{`"data":{}`},
	}, true, nil)
	run(t, tests.ApiScenario{
		Name:            "anonymous can't recompute",
		Method:          http.MethodPost,
		URL:             "/api/admin/weights/recompute",
		ExpectedStatus:  http.StatusUnauthorized,
		ExpectedContent: []string{`"data":{}`},
	}, false, nil)
}

func TestAdminRecompute(t *testing.T) {
	run(t, tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/admin/weights/recompute",
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"keywords":2`, `"learned":1`, `"suggested":0`},
	}, true, func(t testing.TB, app *tests.TestApp, f fixture) {
		k := keyword(t, app, f.keywordID)
		assert.Equal(t, 1, k.GetInt(core.FieldBadHits))
		assert.Equal(t, 2.0, k.GetFloat(core.FieldWeight))
	})
}

func TestAdminReportEdits(t *testing.T) {
	run(t, tests.ApiScenario{
		Name:               "an admin can't edit the story",
		Method:             http.MethodPatch,
		URL:                "/api/collections/reports/records/{report}",
		Body:               strings.NewReader(`{"story":"Something else entirely, long enough to pass."}`),
		ExpectedStatus:     http.StatusBadRequest,
		ExpectedContent:    []string{"story"},
		NotExpectedContent: []string{"Something else"},
	}, true, nil)
	run(t, tests.ApiScenario{
		Name:            "uncounting a report learns the weights again",
		Method:          http.MethodPatch,
		URL:             "/api/collections/reports/records/{report}",
		Body:            strings.NewReader(`{"is_counted":false}`),
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"is_counted":false`},
	}, true, func(t testing.TB, app *tests.TestApp, f fixture) {
		// no counted report contains it any more: the hits drop, the last
		// weight stays
		k := keyword(t, app, f.keywordID)
		assert.Equal(t, 0, k.GetInt(core.FieldBadHits))
		assert.Equal(t, 3.0, k.GetFloat(core.FieldWeight))
		assert.False(t, k.GetDateTime(core.FieldWeightsUpdated).IsZero())
	})
}

func TestAdminKeywordEdits(t *testing.T) {
	run(t, tests.ApiScenario{
		Name:            "an admin can't set the learned weight",
		Method:          http.MethodPatch,
		URL:             "/api/collections/keywords/records/{keyword}",
		Body:            strings.NewReader(`{"weight":0.1}`),
		ExpectedStatus:  http.StatusBadRequest,
		ExpectedContent: []string{"weight"},
	}, true, nil)
	run(t, tests.ApiScenario{
		Name:            "an admin sets the override and turns the phrase off",
		Method:          http.MethodPatch,
		URL:             "/api/collections/keywords/records/{keyword}",
		Body:            strings.NewReader(`{"weight_override":1.2,"is_active":false}`),
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"weight_override":1.2`, `"is_active":false`},
	}, true, nil)
	run(t, tests.ApiScenario{
		Name:            "a new phrase is stored lowercase and learned from the reports",
		Method:          http.MethodPost,
		URL:             "/api/collections/keywords/records",
		Body:            strings.NewReader(`{"phrase":"  First Task ","pattern":"vague_job","weight":3,"bad_hits":9}`),
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"phrase":"first task"`},
	}, true, func(t testing.TB, app *tests.TestApp, f fixture) {
		r, err := app.FindFirstRecordByData(collectionKeywords, core.FieldPhrase, "first task")
		require.NoError(t, err)
		assert.Equal(t, 1, r.GetInt(core.FieldBadHits))
		assert.Equal(t, 2.0, r.GetFloat(core.FieldWeight))
	})
	run(t, tests.ApiScenario{
		Name:            "a new phrase no report contains keeps its starting weight",
		Method:          http.MethodPost,
		URL:             "/api/collections/keywords/records",
		Body:            strings.NewReader(`{"phrase":"biaya pelatihan","pattern":"pay_first","weight":3}`),
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"phrase":"biaya pelatihan"`},
	}, true, func(t testing.TB, app *tests.TestApp, f fixture) {
		r, err := app.FindFirstRecordByData(collectionKeywords, core.FieldPhrase, "biaya pelatihan")
		require.NoError(t, err)
		assert.Equal(t, 0, r.GetInt(core.FieldBadHits))
		assert.Equal(t, 3.0, r.GetFloat(core.FieldWeight))
	})
	run(t, tests.ApiScenario{
		Name:            "a new phrase needs a starting weight of 1, 2 or 3",
		Method:          http.MethodPost,
		URL:             "/api/collections/keywords/records",
		Body:            strings.NewReader(`{"phrase":"biaya pelatihan","pattern":"pay_first","weight":2.7}`),
		ExpectedStatus:  http.StatusBadRequest,
		ExpectedContent: []string{"starting weight"},
	}, true, nil)
}

func TestAdminReviewsSuggestions(t *testing.T) {
	run(t, tests.ApiScenario{
		Name:            "a suggestion is approved only with a pattern",
		Method:          http.MethodPatch,
		URL:             "/api/collections/keywords/records/{pending}",
		Body:            strings.NewReader(`{"review":"approved"}`),
		ExpectedStatus:  http.StatusBadRequest,
		ExpectedContent: []string{"pattern"},
	}, true, nil)
	run(t, tests.ApiScenario{
		Name:            "an admin approves a suggestion with its pattern and an override",
		Method:          http.MethodPatch,
		URL:             "/api/collections/keywords/records/{pending}",
		Body:            strings.NewReader(`{"review":"approved","pattern":"vague_job","weight_override":1.5}`),
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"review":"approved"`, `"pattern":"vague_job"`},
	}, true, nil)
	run(t, tests.ApiScenario{
		Name:            "an admin rejects a suggestion",
		Method:          http.MethodPatch,
		URL:             "/api/collections/keywords/records/{pending}",
		Body:            strings.NewReader(`{"review":"rejected"}`),
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"review":"rejected"`},
	}, true, nil)
	run(t, tests.ApiScenario{
		Name:            "an approved phrase can't go back to pending",
		Method:          http.MethodPatch,
		URL:             "/api/collections/keywords/records/{keyword}",
		Body:            strings.NewReader(`{"review":"pending"}`),
		ExpectedStatus:  http.StatusBadRequest,
		ExpectedContent: []string{"pending"},
	}, true, nil)
	run(t, tests.ApiScenario{
		Name:            "a phrase the team adds is approved at once",
		Method:          http.MethodPost,
		URL:             "/api/collections/keywords/records",
		Body:            strings.NewReader(`{"phrase":"biaya seragam","pattern":"pay_first","weight":2,"review":"pending"}`),
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"review":"approved"`},
	}, true, nil)
}

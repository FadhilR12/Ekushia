package driver

import (
	"reflect"
	"slices"
	"strings"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	pbcore "github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/router"
)

// The collections the admin panel edits through the PocketBase record API.
const (
	collectionAdmins   = "admins"
	collectionReports  = "reports"
	collectionKeywords = "keywords"
)

// startingWeights are the weights a phrase the team adds may start at, by
// severity as in the seed (PRD, Seed list): medium 1, high 2, critical 3.
// Reports that contain the phrase replace it.
var startingWeights = []float64{1, 2, 3}

// bindAdminHooks limits what an admin may change through the record API. The
// API rules only say who may write; these hooks say which fields. A
// superuser in the dashboard is not limited, as the fallback to fix a record.
func (a *API) bindAdminHooks(app pbcore.App) {
	app.OnRecordUpdateRequest(collectionReports).BindFunc(a.handleReportUpdate)
	app.OnRecordUpdateRequest(collectionKeywords).BindFunc(a.handleKeywordUpdate)
	app.OnRecordCreateRequest(collectionKeywords).BindFunc(a.handleKeywordCreate)
}

// handleReportUpdate lets the team only count or uncount a report, then
// learns the weights again so the change reaches the checks at once.
func (a *API) handleReportUpdate(e *pbcore.RecordRequestEvent) error {
	if !e.HasSuperuserAuth() {
		if err := onlyChanged(e.Record, core.FieldIsCounted); err != nil {
			return err
		}
	}
	countedChanged := e.Record.GetBool(core.FieldIsCounted) != e.Record.Original().GetBool(core.FieldIsCounted)
	if err := e.Next(); err != nil {
		return err
	}
	if countedChanged {
		a.recomputeWeights(e)
	}
	return nil
}

// handleKeywordUpdate lets the team only set the override and turn a phrase
// on or off; the hits and the weight belong to the weight job.
func (a *API) handleKeywordUpdate(e *pbcore.RecordRequestEvent) error {
	if !e.HasSuperuserAuth() {
		if err := onlyChanged(e.Record, core.FieldWeightOverride, core.FieldIsActive); err != nil {
			return err
		}
	}
	return e.Next()
}

// handleKeywordCreate stores a new phrase lowercase, starts it with no hits
// at the starting weight of the severity the team picked, then learns its
// weight from the reports already counted.
func (a *API) handleKeywordCreate(e *pbcore.RecordRequestEvent) error {
	e.Record.Set(core.FieldPhrase, strings.ToLower(strings.TrimSpace(e.Record.GetString(core.FieldPhrase))))
	if !e.HasSuperuserAuth() {
		e.Record.Set(core.FieldBadHits, 0)
		e.Record.Set(core.FieldOtherHits, 0)
		if !slices.Contains(startingWeights, e.Record.GetFloat(core.FieldWeight)) {
			return router.NewBadRequestError("Pick the starting weight of the phrase: 1, 2 or 3.", nil)
		}
		e.Record.Set(core.FieldWeightsUpdated, "")
	}
	if err := e.Next(); err != nil {
		return err
	}
	a.recomputeWeights(e)
	return nil
}

// recomputeWeights learns the weights after the team's edit was saved. A
// failure is logged, not returned: the edit is stored and the hourly job
// catches up.
func (a *API) recomputeWeights(e *pbcore.RecordRequestEvent) {
	_, err := a.Service.RecomputeWeights(e.Request.Context())
	if err != nil {
		e.App.Logger().Error("failed to recompute the weights after an admin edit", "err", err)
	}
}

// onlyChanged returns a bad request error naming the first field outside
// allowed whose value differs from the stored record. Its value is never
// put in the error.
func onlyChanged(r *pbcore.Record, allowed ...string) error {
	original := r.Original()
	for _, f := range r.Collection().Fields {
		name := f.GetName()
		if f.Type() == pbcore.FieldTypeAutodate || slices.Contains(allowed, name) {
			continue
		}
		if !reflect.DeepEqual(r.Get(name), original.Get(name)) {
			return router.NewBadRequestError("Field "+name+" can't be changed from the admin panel.", nil)
		}
	}
	return nil
}

package driver

import (
	"net/http"
	"time"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	pbcore "github.com/pocketbase/pocketbase/core"
)

type checkReqBody struct {
	Input string `json:"input"`
}

type stepRespBody struct {
	Do  string `json:"do"`
	Why string `json:"why"`
}

type checkRespBody struct {
	Tier        string         `json:"tier"`
	Label       string         `json:"label"`
	Advice      string         `json:"advice"`
	Steps       []stepRespBody `json:"steps"`
	Basis       string         `json:"basis"`
	ShowAltJobs bool           `json:"showAltJobs"`
}

func newCheckRespBody(r core.CheckResult) checkRespBody {
	steps := make([]stepRespBody, 0, len(r.Steps))
	for _, s := range r.Steps {
		steps = append(steps, stepRespBody{Do: s.Do, Why: s.Why})
	}
	return checkRespBody{
		Tier:        string(r.Tier),
		Label:       r.Label,
		Advice:      r.Advice,
		Steps:       steps,
		Basis:       r.Basis,
		ShowAltJobs: r.ShowAltJobs,
	}
}

// serveCheck handles POST /api/check. The input is never stored or logged.
func (a *API) serveCheck(e *pbcore.RequestEvent) error {
	var rb checkReqBody
	err := e.BindBody(&rb)
	if err != nil {
		return e.BadRequestError("Invalid request body.", err)
	}
	result, err := a.Service.Check(e.Request.Context(), core.CheckRequest{Input: rb.Input})
	if err != nil {
		return toApiError(err)
	}
	return e.JSON(http.StatusOK, newCheckRespBody(*result))
}

type reportReqBody struct {
	PlatformName string   `json:"platform_name"`
	Link         string   `json:"link"`
	ReceivedText string   `json:"received_text"`
	Outcome      string   `json:"outcome"`
	Patterns     []string `json:"patterns"`
	OtherFlag    string   `json:"other_flag"`
	Story        string   `json:"story"`
	Contact      string   `json:"contact"`
	Consent      bool     `json:"consent"`
}

// serveReport handles POST /api/reports. The response carries no private
// data, and the report is never logged.
func (a *API) serveReport(e *pbcore.RequestEvent) error {
	var rb reportReqBody
	err := e.BindBody(&rb)
	if err != nil {
		return e.BadRequestError("Invalid request body.", nil)
	}
	err = a.Service.Report(e.Request.Context(), core.ReportRequest{
		PlatformName: rb.PlatformName,
		Link:         rb.Link,
		ReceivedText: rb.ReceivedText,
		Outcome:      rb.Outcome,
		Patterns:     rb.Patterns,
		OtherFlag:    rb.OtherFlag,
		Story:        rb.Story,
		Contact:      rb.Contact,
		Consent:      rb.Consent,
		ReporterIP:   e.RealIP(),
		UserAgent:    e.Request.UserAgent(),
	})
	if err != nil {
		return toApiError(err)
	}
	return e.JSON(http.StatusCreated, map[string]any{})
}

type recomputeRespBody struct {
	Keywords  int    `json:"keywords"`
	Learned   int    `json:"learned"`
	Suggested int    `json:"suggested"`
	At        string `json:"at"`
}

// serveRecomputeWeights handles POST /api/admin/weights/recompute, the admin
// panel's "Hitung ulang bobot".
func (a *API) serveRecomputeWeights(e *pbcore.RequestEvent) error {
	res, err := a.Service.RecomputeWeights(e.Request.Context())
	if err != nil {
		return toApiError(err)
	}
	return e.JSON(http.StatusOK, recomputeRespBody{
		Keywords:  res.Keywords,
		Learned:   res.Learned,
		Suggested: res.Suggested,
		At:        res.At.UTC().Format(time.RFC3339),
	})
}

package driver

import (
	"net/http"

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

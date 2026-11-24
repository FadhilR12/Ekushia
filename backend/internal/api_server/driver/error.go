package driver

import (
	"errors"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	validation "github.com/pocketbase/ozzo-validation/v4"
	"github.com/pocketbase/pocketbase/tools/router"
)

// toApiError converts the core error into the PocketBase API error. Field
// errors keep their Bahasa Indonesia message for the public web.
func toApiError(err error) *router.ApiError {
	var coreErr *core.Error
	var vErrs core.ValidationErrors
	switch {
	case errors.As(err, &vErrs):
		fieldErrs := validation.Errors{}
		for field, fieldErr := range vErrs {
			fieldErrs[field] = validation.NewError(fieldErr.ErrCode, fieldErr.Message)
		}
		return router.NewBadRequestError("Some fields are invalid.", fieldErrs)
	case errors.As(err, &coreErr) && coreErr.ErrCode == core.ErrCodeBadRequest:
		return router.NewBadRequestError(coreErr.Message, nil)
	default:
		return router.NewInternalServerError("Something went wrong while processing the request.", err)
	}
}

package core

import (
	"fmt"
	"sort"
	"strings"
)

const (
	ErrCodeBadRequest = "ERR_BAD_REQUEST"
	ErrCodeRequired   = "ERR_REQUIRED"
	ErrCodeTooLong    = "ERR_TOO_LONG"
	ErrCodeTooShort   = "ERR_TOO_SHORT"
	ErrCodeInvalid    = "ERR_INVALID"
)

type Error struct {
	ErrCode string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%v - %v", e.ErrCode, e.Message)
}

func NewBadRequestError(msg string) *Error {
	return &Error{ErrCode: ErrCodeBadRequest, Message: msg}
}

// ValidationErrors maps a request field to the reason its value is invalid.
// The messages are in Bahasa Indonesia, ready to show to the reader.
type ValidationErrors map[string]*Error

func (e ValidationErrors) Error() string {
	fields := make([]string, 0, len(e))
	for field, err := range e {
		fields = append(fields, fmt.Sprintf("%v: %v", field, err.Message))
	}
	sort.Strings(fields)
	return "invalid fields: " + strings.Join(fields, "; ")
}

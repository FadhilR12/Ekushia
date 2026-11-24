package core

import (
	"strings"
	"unicode/utf8"
)

// MaxInputLength caps the pasted text, a long recruiter email fits easily.
const MaxInputLength = 5000

// CheckRequest is what the reader pasted: a link, a vacancy text or a
// recruiter message.
type CheckRequest struct {
	Input string
}

// validate trims the input and checks its length.
func (r CheckRequest) validate() (string, error) {
	input := strings.TrimSpace(r.Input)
	if input == "" {
		return "", ValidationErrors{
			FieldInput: {ErrCode: ErrCodeRequired, Message: "Tempel dulu link atau teks lowongannya."},
		}
	}
	if utf8.RuneCountInString(input) > MaxInputLength {
		return "", ValidationErrors{
			FieldInput: {ErrCode: ErrCodeTooLong, Message: "Teksnya terlalu panjang. Tempel bagian yang paling penting saja, maksimal 5.000 karakter."},
		}
	}
	return input, nil
}

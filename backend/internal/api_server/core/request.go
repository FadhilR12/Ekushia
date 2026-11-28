package core

import (
	"fmt"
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

// The limits of the report fields (PRD, Reports).
const (
	minPlatformName = 2
	maxPlatformName = 80
	maxLink         = 300
	maxReceivedText = 3000
	maxOtherFlag    = 200
	minStory        = 30
	maxStory        = 2000
	maxContact      = 120
)

// ReportRequest is what a member filled in the report form, with the IP and
// user agent of the request to count one reporter once.
type ReportRequest struct {
	PlatformName string
	Link         string
	ReceivedText string
	Outcome      string
	Patterns     []string
	OtherFlag    string
	Story        string
	Contact      string
	Consent      bool
	ReporterIP   string
	UserAgent    string
}

// validate trims the fields and checks them. The messages are the ones shown
// under each field of the report form.
func (r ReportRequest) validate() (Report, error) {
	rep := Report{
		PlatformName: strings.TrimSpace(r.PlatformName),
		Link:         strings.TrimSpace(r.Link),
		ReceivedText: strings.TrimSpace(r.ReceivedText),
		Outcome:      Outcome(strings.TrimSpace(r.Outcome)),
		OtherFlag:    strings.TrimSpace(r.OtherFlag),
		Story:        strings.TrimSpace(r.Story),
		Contact:      strings.TrimSpace(r.Contact),
	}
	errs := ValidationErrors{}
	tooLong := func(field, value string, max int, msg string) {
		if utf8.RuneCountInString(value) > max {
			errs[field] = &Error{ErrCode: ErrCodeTooLong, Message: msg}
		}
	}

	switch n := utf8.RuneCountInString(rep.PlatformName); {
	case n < minPlatformName:
		errs[FieldPlatformName] = &Error{ErrCode: ErrCodeRequired, Message: "Tulis nama platform atau perusahaannya, minimal 2 huruf."}
	case n > maxPlatformName:
		errs[FieldPlatformName] = &Error{ErrCode: ErrCodeTooLong, Message: "Nama platform atau perusahaannya terlalu panjang, maksimal 80 karakter."}
	}
	tooLong(FieldLink, rep.Link, maxLink, "Link atau domainnya terlalu panjang, maksimal 300 karakter.")
	tooLong(FieldReceivedText, rep.ReceivedText, maxReceivedText, "Teksnya terlalu panjang, maksimal 3.000 karakter.")

	switch rep.Outcome {
	case OutcomePaid, OutcomeNotPaid, OutcomeInProcess, OutcomeStopped:
	default:
		errs[FieldOutcome] = &Error{ErrCode: ErrCodeRequired, Message: "Pilih salah satu: bagaimana akhirnya?"}
	}

	known := map[Pattern]bool{}
	for _, p := range Patterns {
		known[p] = true
	}
	seen := map[Pattern]bool{}
	for _, raw := range r.Patterns {
		p := Pattern(strings.TrimSpace(raw))
		if !known[p] {
			errs[FieldPatterns] = &Error{ErrCode: ErrCodeInvalid, Message: "Ada pilihan yang tidak kami kenali. Muat ulang halaman lalu pilih lagi."}
			break
		}
		if !seen[p] {
			seen[p] = true
			rep.Patterns = append(rep.Patterns, p)
		}
	}
	tooLong(FieldOtherFlag, rep.OtherFlag, maxOtherFlag, "Tulis lebih singkat, maksimal 200 karakter.")

	switch n := utf8.RuneCountInString(rep.Story); {
	case n < minStory:
		errs[FieldStory] = &Error{ErrCode: ErrCodeTooShort, Message: fmt.Sprintf("Ceritakan sedikit lebih panjang, minimal 30 karakter (sekarang %d).", n)}
	case n > maxStory:
		errs[FieldStory] = &Error{ErrCode: ErrCodeTooLong, Message: "Ceritanya terlalu panjang, maksimal 2.000 karakter."}
	}
	tooLong(FieldContact, rep.Contact, maxContact, "Kontaknya terlalu panjang, maksimal 120 karakter.")

	if !r.Consent {
		errs[FieldConsent] = &Error{ErrCode: ErrCodeRequired, Message: "Centang pernyataan ini dulu supaya ceritamu bisa kami terima."}
	}

	if len(errs) > 0 {
		return Report{}, errs
	}
	return rep, nil
}

package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func validReport() core.ReportRequest {
	return core.ReportRequest{
		PlatformName: "  Outlier ",
		Link:         "outlier.ai/experts",
		Outcome:      "paid",
		Patterns:     []string{"chat_only", "pay_first", "chat_only"},
		OtherFlag:    "diminta mengajak teman",
		Story:        "Saya melamar lewat situs resminya dan dibayar tiap minggu lewat PayPal.",
		Contact:      "0812 0000 0000",
		Consent:      true,
		ReporterIP:   "203.0.113.7",
		UserAgent:    "Mozilla/5.0",
	}
}

func TestReportStoresRecognizedPlatform(t *testing.T) {
	svc, d := newService(t)
	var stored core.Report
	d.storage.On("CreateReport", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		stored = args.Get(1).(core.Report)
	}).Return(nil).Once()

	require.NoError(t, svc.Report(context.Background(), validReport()))
	assert.Equal(t, "Outlier", stored.PlatformName)
	assert.Equal(t, "outlier", stored.PlatformID)
	assert.Equal(t, core.OutcomePaid, stored.Outcome)
	assert.Equal(t, []core.Pattern{core.PatternChatOnly, core.PatternPayFirst}, stored.Patterns)
	assert.Equal(t, "diminta mengajak teman", stored.OtherFlag)
	assert.True(t, stored.IsCounted)
	assert.Len(t, stored.ReporterHash, 64)
	assert.NotContains(t, stored.ReporterHash, "203.0.113.7")
	d.storage.AssertExpectations(t)
}

func TestReportUnknownPlatform(t *testing.T) {
	svc, d := newService(t)
	var stored core.Report
	d.storage.On("CreateReport", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		stored = args.Get(1).(core.Report)
	}).Return(nil).Once()

	req := validReport()
	req.PlatformName, req.Link = "PT Maju Jaya", ""
	require.NoError(t, svc.Report(context.Background(), req))
	assert.Empty(t, stored.PlatformID)
}

func TestReportHashCountsOneReporter(t *testing.T) {
	svc, d := newService(t)
	var hashes []string
	d.storage.On("CreateReport", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		hashes = append(hashes, args.Get(1).(core.Report).ReporterHash)
	}).Return(nil)

	same, other := validReport(), validReport()
	other.ReporterIP = "198.51.100.1"
	for _, r := range []core.ReportRequest{validReport(), same, other} {
		require.NoError(t, svc.Report(context.Background(), r))
	}
	assert.Equal(t, hashes[0], hashes[1])
	assert.NotEqual(t, hashes[0], hashes[2])
}

func TestReportValidation(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(r *core.ReportRequest)
		field string
		msg   string
	}{
		{"platform too short", func(r *core.ReportRequest) { r.PlatformName = " a " }, core.FieldPlatformName, "minimal 2 huruf"},
		{"platform too long", func(r *core.ReportRequest) { r.PlatformName = strings.Repeat("a", 81) }, core.FieldPlatformName, "maksimal 80"},
		{"link too long", func(r *core.ReportRequest) { r.Link = strings.Repeat("a", 301) }, core.FieldLink, "maksimal 300"},
		{"received too long", func(r *core.ReportRequest) { r.ReceivedText = strings.Repeat("é", 3001) }, core.FieldReceivedText, "3.000"},
		{"no outcome", func(r *core.ReportRequest) { r.Outcome = "" }, core.FieldOutcome, "bagaimana akhirnya"},
		{"unknown outcome", func(r *core.ReportRequest) { r.Outcome = "legit" }, core.FieldOutcome, "bagaimana akhirnya"},
		{"unknown pattern", func(r *core.ReportRequest) { r.Patterns = []string{"other"} }, core.FieldPatterns, "tidak kami kenali"},
		{"other flag too long", func(r *core.ReportRequest) { r.OtherFlag = strings.Repeat("a", 201) }, core.FieldOtherFlag, "maksimal 200"},
		{"story too short", func(r *core.ReportRequest) { r.Story = "  terlalu singkat  " }, core.FieldStory, "(sekarang 15)"},
		{"story too long", func(r *core.ReportRequest) { r.Story = strings.Repeat("a", 2001) }, core.FieldStory, "2.000"},
		{"contact too long", func(r *core.ReportRequest) { r.Contact = strings.Repeat("a", 121) }, core.FieldContact, "maksimal 120"},
		{"no consent", func(r *core.ReportRequest) { r.Consent = false }, core.FieldConsent, "Centang pernyataan"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, d := newService(t)
			req := validReport()
			c.edit(&req)

			err := svc.Report(context.Background(), req)
			var vErrs core.ValidationErrors
			require.True(t, errors.As(err, &vErrs), "got %v", err)
			require.Contains(t, vErrs, c.field)
			assert.Contains(t, vErrs[c.field].Message, c.msg)
			assert.Len(t, vErrs, 1)
			d.storage.AssertNotCalled(t, "CreateReport", mock.Anything, mock.Anything)
		})
	}
}

func TestReportStorageErrorHasNoReportText(t *testing.T) {
	svc, d := newService(t)
	d.storage.On("CreateReport", mock.Anything, mock.Anything).Return(errors.New("disk full")).Once()

	err := svc.Report(context.Background(), validReport())
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "PayPal")
	assert.NotContains(t, err.Error(), "0812")
}

func TestClearOldContacts(t *testing.T) {
	svc, d := newService(t)
	d.storage.On("ClearContactsBefore", mock.Anything, now.UTC().Add(-core.ContactRetention)).Return(3, nil).Once()

	require.NoError(t, svc.ClearOldContacts(context.Background()))
	d.storage.AssertExpectations(t)
}

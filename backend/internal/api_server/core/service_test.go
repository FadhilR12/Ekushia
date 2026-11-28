package core_test

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var seedKeywords = []core.Keyword{
	{Phrase: "registration fee", Pattern: core.PatternPayFirst, Weight: 1.5, IsActive: true},
	{Phrase: "biaya pendaftaran", Pattern: core.PatternPayFirst, Weight: 1.5, IsActive: true},
	{Phrase: "telegram", Pattern: core.PatternChatOnly, Weight: 1.5, IsActive: true},
	{Phrase: "@gmail.com", Pattern: core.PatternFreeEmail, Weight: 1.5, IsActive: true},
}

var seedPlatforms = []core.Platform{
	{ID: "outlier", Name: "Outlier", Domains: []string{"outlier.ai"}},
}

var now = time.Date(2026, 11, 24, 23, 30, 0, 0, time.FixedZone("WIB", 7*3600))

type deps struct {
	storage *mockStorage
	fetcher *mockFetcher
}

func newService(t *testing.T) (core.Service, deps) {
	d := deps{storage: &mockStorage{}, fetcher: &mockFetcher{}}
	d.storage.On("ListActiveKeywords", mock.Anything).Return(seedKeywords, nil).Maybe()
	d.storage.On("ListPlatforms", mock.Anything).Return(seedPlatforms, nil).Maybe()
	svc, err := core.NewService(core.ServiceConfig{
		Storage:      d.storage,
		PageFetcher:  d.fetcher,
		ReporterSalt: "test-salt",
		Now:          func() time.Time { return now },
	})
	require.NoError(t, err)
	return svc, d
}

func TestCheckCautionEnglish(t *testing.T) {
	svc, d := newService(t)
	d.storage.On("IncrementCheckStat", mock.Anything, "2026-11-24", core.TierCaution).Return(nil).Once()

	res, err := svc.Check(context.Background(), core.CheckRequest{
		Input: "Congratulations, you have been shortlisted! To proceed, please pay a registration fee of $25 and contact our HR manager on Telegram.",
	})
	require.NoError(t, err)
	assert.Equal(t, core.TierCaution, res.Tier)
	assert.Equal(t, "Tunda dulu", res.Label)
	assert.True(t, res.ShowAltJobs)
	require.Len(t, res.Steps, 3)
	assert.Equal(t, "Jangan transfer uang apa pun.", res.Steps[0].Do)
	assert.Contains(t, res.Steps[0].Why, "“registration fee”")
	assert.Equal(t, "Pindahkan obrolan ke email resmi perusahaan.", res.Steps[1].Do)
	assert.Contains(t, res.Steps[2].Do, "situs resmi atau LinkedIn")
	assert.Contains(t, res.Basis, "2 tanda bahaya")
	d.fetcher.AssertNotCalled(t, "Fetch", mock.Anything, mock.Anything)
	d.storage.AssertExpectations(t)
}

func TestCheckPositiveFromLink(t *testing.T) {
	svc, d := newService(t)
	d.fetcher.On("Fetch", mock.Anything, "https://outlier.ai/experts").Return("Earn money training AI. Flexible hours.", nil).Once()
	d.storage.On("GetReportStats", mock.Anything, "outlier", now.Add(-core.ReportWindow)).Return(core.ReportStats{Paid: 10, NotPaid: 1, InProcess: 1}, nil).Once()
	d.storage.On("IncrementCheckStat", mock.Anything, "2026-11-24", core.TierPositive).Return(nil).Once()

	res, err := svc.Check(context.Background(), core.CheckRequest{Input: "outlier.ai/experts"})
	require.NoError(t, err)
	assert.Equal(t, core.TierPositive, res.Tier)
	assert.Equal(t, "Boleh lanjut", res.Label)
	assert.Contains(t, res.Advice, "12 anggota yang pernah mencoba Outlier")
	assert.Equal(t, "Daftar hanya lewat situs resmi outlier.ai.", res.Steps[0].Do)
	assert.False(t, res.ShowAltJobs)
	for _, s := range res.Steps {
		assert.NotContains(t, strings.ToLower(s.Why+s.Do), "tidak dibayar")
	}
	d.fetcher.AssertExpectations(t)
}

func TestCheckFlagOnFetchedPageOnly(t *testing.T) {
	svc, d := newService(t)
	d.fetcher.On("Fetch", mock.Anything, "https://jobs.example.com/123").
		Return("Send your CV to hiring.team@gmail.com and pay the registration fee.", nil).Once()
	d.storage.On("IncrementCheckStat", mock.Anything, mock.Anything, core.TierCaution).Return(nil).Once()

	res, err := svc.Check(context.Background(), core.CheckRequest{Input: "https://jobs.example.com/123"})
	require.NoError(t, err)
	assert.Equal(t, core.TierCaution, res.Tier)
	assert.Contains(t, res.Steps[0].Why, "Halaman lowongan ini")
}

func TestCheckCleanTextWhenFetchFails(t *testing.T) {
	svc, d := newService(t)
	d.fetcher.On("Fetch", mock.Anything, mock.Anything).Return("", errors.New("timeout")).Once()
	d.storage.On("IncrementCheckStat", mock.Anything, mock.Anything, core.TierPositive).Return(errors.New("db down")).Once()

	res, err := svc.Check(context.Background(), core.CheckRequest{Input: "https://unknown-company.example/careers"})
	require.NoError(t, err, "a failed fetch or counter never fails the check")
	assert.Equal(t, core.TierPositive, res.Tier, "no red flag and no community verdict: the text decides")
	assert.Equal(t, "Boleh lanjut", res.Label)
	assert.Contains(t, res.Advice, "tidak menemukan tanda bahaya")
	assert.Len(t, res.Steps, 3)
	assert.Contains(t, res.Basis, "belum ada laporan anggota tentang perusahaan ini")
}

func TestCheckContestedPlatformStaysMixed(t *testing.T) {
	svc, d := newService(t)
	d.fetcher.On("Fetch", mock.Anything, mock.Anything).Return("Earn money training AI.", nil).Once()
	d.storage.On("GetReportStats", mock.Anything, "outlier", mock.Anything).Return(core.ReportStats{Paid: 8, NotPaid: 3, InProcess: 1}, nil).Once()
	d.storage.On("IncrementCheckStat", mock.Anything, mock.Anything, core.TierMixed).Return(nil).Once()

	res, err := svc.Check(context.Background(), core.CheckRequest{Input: "outlier.ai/experts"})
	require.NoError(t, err)
	assert.Equal(t, core.TierMixed, res.Tier, "the community decides over a clean text")
	assert.Contains(t, res.Advice, "Pengalaman anggota tentang Outlier belum menunjukkan hasil yang jelas")
}

func TestCheckRejectsEmptyAndLongInput(t *testing.T) {
	svc, _ := newService(t)

	_, err := svc.Check(context.Background(), core.CheckRequest{Input: "   "})
	var vErrs core.ValidationErrors
	require.ErrorAs(t, err, &vErrs)
	assert.Equal(t, core.ErrCodeRequired, vErrs[core.FieldInput].ErrCode)

	_, err = svc.Check(context.Background(), core.CheckRequest{Input: strings.Repeat("a", core.MaxInputLength+1)})
	require.ErrorAs(t, err, &vErrs)
	assert.Equal(t, core.ErrCodeTooLong, vErrs[core.FieldInput].ErrCode)
}

func TestCopyHasNoVerdictWords(t *testing.T) {
	svc, d := newService(t)
	d.fetcher.On("Fetch", mock.Anything, mock.Anything).Return("", nil).Maybe()
	d.storage.On("GetReportStats", mock.Anything, mock.Anything, mock.Anything).Return(core.ReportStats{Paid: 10, NotPaid: 1, InProcess: 1}, nil).Maybe()
	d.storage.On("IncrementCheckStat", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

	inputs := []string{
		"bayar biaya pendaftaran lalu hubungi via telegram",
		"outlier.ai",
		"We are hiring a Remote Frontend Engineer",
		"email me at hr@gmail.com",
	}
	for _, in := range inputs {
		res, err := svc.Check(context.Background(), core.CheckRequest{Input: in})
		require.NoError(t, err)
		text := strings.ToLower(res.Label + res.Advice + res.Basis)
		for _, s := range res.Steps {
			text += strings.ToLower(s.Do + s.Why)
		}
		for _, banned := range []string{"scam", "penipu", "legit", "aman", "terpercaya", "sinyal", "grup"} {
			re := regexp.MustCompile(`\b` + banned + `\b`)
			assert.False(t, re.MatchString(text), "input %q says %q: %s", in, banned, text)
		}
	}
}

// mocks

type mockStorage struct {
	mock.Mock
}

func (m *mockStorage) ListActiveKeywords(ctx context.Context) ([]core.Keyword, error) {
	args := m.Called(ctx)
	return args.Get(0).([]core.Keyword), args.Error(1)
}

func (m *mockStorage) ListPlatforms(ctx context.Context) ([]core.Platform, error) {
	args := m.Called(ctx)
	return args.Get(0).([]core.Platform), args.Error(1)
}

func (m *mockStorage) GetReportStats(ctx context.Context, platformID string, since time.Time) (core.ReportStats, error) {
	args := m.Called(ctx, platformID, since)
	return args.Get(0).(core.ReportStats), args.Error(1)
}

func (m *mockStorage) IncrementCheckStat(ctx context.Context, day string, tier core.Tier) error {
	args := m.Called(ctx, day, tier)
	return args.Error(0)
}

func (m *mockStorage) CreateReport(ctx context.Context, report core.Report) error {
	args := m.Called(ctx, report)
	return args.Error(0)
}

func (m *mockStorage) ClearContactsBefore(ctx context.Context, cutoff time.Time) (int, error) {
	args := m.Called(ctx, cutoff)
	return args.Int(0), args.Error(1)
}

func (m *mockStorage) ListKeywords(ctx context.Context) ([]core.Keyword, error) {
	args := m.Called(ctx)
	return args.Get(0).([]core.Keyword), args.Error(1)
}

func (m *mockStorage) ListCountedReports(ctx context.Context) ([]core.Report, error) {
	args := m.Called(ctx)
	return args.Get(0).([]core.Report), args.Error(1)
}

func (m *mockStorage) UpdateKeywordWeights(ctx context.Context, weights []core.KeywordWeight, at time.Time) error {
	args := m.Called(ctx, weights, at)
	return args.Error(0)
}

func (m *mockStorage) CreateSuggestions(ctx context.Context, suggestions []core.Suggestion) error {
	args := m.Called(ctx, suggestions)
	return args.Error(0)
}

type mockFetcher struct {
	mock.Mock
}

func (m *mockFetcher) Fetch(ctx context.Context, url string) (string, error) {
	args := m.Called(ctx, url)
	return args.String(0), args.Error(1)
}

func TestRecomputeWeights(t *testing.T) {
	svc, d := newService(t)
	d.storage.On("ListKeywords", mock.Anything).Return([]core.Keyword{
		{ID: "fee", Phrase: "registration fee", Weight: 3, WeightOverride: 1},
		{ID: "joki", Phrase: "joki", Weight: 2},
	}, nil).Once()
	d.storage.On("ListCountedReports", mock.Anything).Return([]core.Report{
		{ReporterHash: "a", PlatformName: "Acme", Outcome: core.OutcomeNotPaid, ReceivedText: "Pay the registration fee."},
	}, nil).Once()
	d.storage.On("UpdateKeywordWeights", mock.Anything, []core.KeywordWeight{
		{ID: "fee", BadHits: 1, Weight: 2},
		{ID: "joki", Weight: 2},
	}, now.UTC()).Return(nil).Once()

	res, err := svc.RecomputeWeights(context.Background())
	require.NoError(t, err)
	assert.Equal(t, &core.WeightsResult{Keywords: 2, Learned: 1, At: now.UTC()}, res)
	// one reporter suggests nothing
	d.storage.AssertNotCalled(t, "CreateSuggestions", mock.Anything, mock.Anything)
	d.storage.AssertExpectations(t)
}

func TestRecomputeWeightsStorageFails(t *testing.T) {
	svc, d := newService(t)
	d.storage.On("ListKeywords", mock.Anything).Return([]core.Keyword{}, nil).Once()
	d.storage.On("ListCountedReports", mock.Anything).Return([]core.Report{}, errors.New("db down")).Once()

	_, err := svc.RecomputeWeights(context.Background())
	require.Error(t, err)
	d.storage.AssertNotCalled(t, "UpdateKeywordWeights", mock.Anything, mock.Anything, mock.Anything)
}

func TestRecomputeWeightsStoresSuggestionsFirst(t *testing.T) {
	svc, d := newService(t)
	msg := "Please pay the training fee before you start."
	stored := []core.Keyword{{ID: "fee", Phrase: "training fee", Review: core.ReviewPending, Weight: 2.3}}
	d.storage.On("ListKeywords", mock.Anything).Return([]core.Keyword{}, nil).Once()
	d.storage.On("ListCountedReports", mock.Anything).Return([]core.Report{
		{ReporterHash: "a", PlatformName: "X", Outcome: core.OutcomeNotPaid, ReceivedText: msg},
		{ReporterHash: "b", PlatformName: "Y", Outcome: core.OutcomeNotPaid, ReceivedText: msg},
	}, nil).Once()
	d.storage.On("CreateSuggestions", mock.Anything, mock.MatchedBy(func(s []core.Suggestion) bool {
		return len(s) > 0 && s[0].Phrase == "training fee"
	})).Return(nil).Once()
	// the keywords are listed again, so the suggestions get their weights
	d.storage.On("ListKeywords", mock.Anything).Return(stored, nil).Once()
	d.storage.On("UpdateKeywordWeights", mock.Anything, []core.KeywordWeight{
		{ID: "fee", BadHits: 2, Weight: 2.3},
	}, now.UTC()).Return(nil).Once()

	res, err := svc.RecomputeWeights(context.Background())
	require.NoError(t, err)
	assert.Positive(t, res.Suggested)
	d.storage.AssertExpectations(t)
}

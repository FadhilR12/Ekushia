package pocketbase

import (
	"context"
	"fmt"
	"time"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	"github.com/ghazlabs/ekushia/backend/internal/shared/utils"
	"github.com/pocketbase/dbx"
	pbcore "github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/security"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Storage implements core.Storage on the PocketBase collections.
type Storage struct {
	StorageConfig
}

type StorageConfig struct {
	App pbcore.App `validate:"required"`
}

func NewStorage(cfg StorageConfig) (*Storage, error) {
	err := utils.ValidateStruct(cfg)
	if err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return &Storage{StorageConfig: cfg}, nil
}

func (s *Storage) ListActiveKeywords(ctx context.Context) ([]core.Keyword, error) {
	records, err := s.App.FindRecordsByFilter(
		collectionKeywords,
		core.FieldIsActive+" = true && "+core.FieldReview+" = {:approved}",
		"", 0, 0,
		dbx.Params{"approved": string(core.ReviewApproved)},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to find the active keywords: %w", err)
	}
	keywords := make([]core.Keyword, 0, len(records))
	for _, r := range records {
		keywords = append(keywords, toKeyword(r))
	}
	return keywords, nil
}

func (s *Storage) ListPlatforms(ctx context.Context) ([]core.Platform, error) {
	records, err := s.App.FindAllRecords(collectionPlatforms)
	if err != nil {
		return nil, fmt.Errorf("failed to find the platforms: %w", err)
	}
	platforms := make([]core.Platform, 0, len(records))
	for _, r := range records {
		platforms = append(platforms, toPlatform(r))
	}
	return platforms, nil
}

func (s *Storage) GetReportStats(ctx context.Context, platformID string, since time.Time) (core.ReportStats, error) {
	// newest first, so the latest report of each reporter is kept
	records, err := s.App.FindRecordsByFilter(
		collectionReports,
		core.FieldPlatform+" = {:platform} && "+core.FieldIsCounted+" = true && created >= {:since}",
		"-created", 0, 0,
		dbx.Params{"platform": platformID, "since": since.UTC().Format(types.DefaultDateLayout)},
	)
	if err != nil {
		return core.ReportStats{}, fmt.Errorf("failed to find the reports: %w", err)
	}

	var stats core.ReportStats
	seen := map[string]bool{}
	for _, r := range records {
		reporter := r.GetString(core.FieldReporterHash)
		if seen[reporter] {
			continue
		}
		seen[reporter] = true
		switch core.Outcome(r.GetString(core.FieldOutcome)) {
		case core.OutcomePaid:
			stats.Paid++
		case core.OutcomeNotPaid:
			stats.NotPaid++
		case core.OutcomeInProcess:
			stats.InProcess++
		case core.OutcomeStopped:
			stats.Stopped++
		}
	}
	return stats, nil
}

func (s *Storage) IncrementCheckStat(ctx context.Context, day string, tier core.Tier) error {
	// one statement, so concurrent checks never lose a count
	_, err := s.App.DB().NewQuery(
		"INSERT INTO {{" + collectionCheckStats + "}} ([[id]], [[day]], [[tier]], [[count]]) " +
			"VALUES ({:id}, {:day}, {:tier}, 1) " +
			"ON CONFLICT ([[day]], [[tier]]) DO UPDATE SET [[count]] = [[count]] + 1",
	).WithContext(ctx).Bind(dbx.Params{
		"id":   security.RandomStringWithAlphabet(15, "abcdefghijklmnopqrstuvwxyz0123456789"),
		"day":  day,
		"tier": string(tier),
	}).Execute()
	if err != nil {
		return fmt.Errorf("failed to increment the check stat: %w", err)
	}
	return nil
}

func (s *Storage) CreateReport(ctx context.Context, report core.Report) error {
	c, err := s.App.FindCachedCollectionByNameOrId(collectionReports)
	if err != nil {
		return fmt.Errorf("failed to find the reports collection: %w", err)
	}
	patterns := make([]string, 0, len(report.Patterns))
	for _, p := range report.Patterns {
		patterns = append(patterns, string(p))
	}
	r := pbcore.NewRecord(c)
	r.Set(core.FieldPlatformName, report.PlatformName)
	r.Set(core.FieldPlatform, report.PlatformID)
	r.Set(core.FieldLink, report.Link)
	r.Set(core.FieldReceivedText, report.ReceivedText)
	r.Set(core.FieldOutcome, string(report.Outcome))
	r.Set(core.FieldPatterns, patterns)
	r.Set(core.FieldOtherFlag, report.OtherFlag)
	r.Set(core.FieldStory, report.Story)
	r.Set(core.FieldContact, report.Contact)
	r.Set(core.FieldConsent, true)
	r.Set(core.FieldReporterHash, report.ReporterHash)
	r.Set(core.FieldIsCounted, report.IsCounted)
	// the validation error of PocketBase names the fields, never their values
	err = s.App.SaveWithContext(ctx, r)
	if err != nil {
		return fmt.Errorf("failed to save the report: %w", err)
	}
	return nil
}

func (s *Storage) ClearContactsBefore(ctx context.Context, cutoff time.Time) (int, error) {
	res, err := s.App.DB().NewQuery(
		"UPDATE {{" + collectionReports + "}} SET [[" + core.FieldContact + "]] = '' " +
			"WHERE [[" + core.FieldContact + "]] != '' AND [[created]] < {:cutoff}",
	).WithContext(ctx).Bind(dbx.Params{
		"cutoff": cutoff.UTC().Format(types.DefaultDateLayout),
	}).Execute()
	if err != nil {
		return 0, fmt.Errorf("failed to clear the contacts: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to count the cleared contacts: %w", err)
	}
	return int(n), nil
}

func (s *Storage) ListKeywords(ctx context.Context) ([]core.Keyword, error) {
	records, err := s.App.FindAllRecords(collectionKeywords)
	if err != nil {
		return nil, fmt.Errorf("failed to find the keywords: %w", err)
	}
	keywords := make([]core.Keyword, 0, len(records))
	for _, r := range records {
		keywords = append(keywords, toKeyword(r))
	}
	return keywords, nil
}

func (s *Storage) ListCountedReports(ctx context.Context) ([]core.Report, error) {
	records, err := s.App.FindRecordsByFilter(
		collectionReports,
		core.FieldIsCounted+" = true",
		"-created", 0, 0,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to find the counted reports: %w", err)
	}
	reports := make([]core.Report, 0, len(records))
	for _, r := range records {
		reports = append(reports, toReport(r))
	}
	return reports, nil
}

func (s *Storage) UpdateKeywordWeights(ctx context.Context, weights []core.KeywordWeight, at time.Time) error {
	stamp := at.UTC().Format(types.DefaultDateLayout)
	// raw updates, so the weight job neither changes `updated` nor runs the
	// record hooks meant for the team's edits
	err := s.App.RunInTransaction(func(tx pbcore.App) error {
		for _, w := range weights {
			_, err := tx.DB().Update(collectionKeywords, dbx.Params{
				core.FieldBadHits:        w.BadHits,
				core.FieldOtherHits:      w.OtherHits,
				core.FieldWeight:         w.Weight,
				core.FieldWeightsUpdated: stamp,
			}, dbx.HashExp{"id": w.ID}).WithContext(ctx).Execute()
			if err != nil {
				return fmt.Errorf("failed to update keyword %v: %w", w.ID, err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to update the keyword weights: %w", err)
	}
	return nil
}

// suggestionSource is the source of a phrase suggested from the reports.
const suggestionSource = "usulan dari laporan"

func (s *Storage) CreateSuggestions(ctx context.Context, suggestions []core.Suggestion) error {
	c, err := s.App.FindCachedCollectionByNameOrId(collectionKeywords)
	if err != nil {
		return fmt.Errorf("failed to find the keywords collection: %w", err)
	}
	return s.App.RunInTransaction(func(tx pbcore.App) error {
		for _, sg := range suggestions {
			r := pbcore.NewRecord(c)
			r.Set(core.FieldPhrase, sg.Phrase)
			r.Set(core.FieldPattern, string(sg.Pattern))
			r.Set(core.FieldSource, suggestionSource)
			r.Set(core.FieldReview, string(core.ReviewPending))
			r.Set(core.FieldBadHits, sg.BadHits)
			r.Set(core.FieldOtherHits, sg.OtherHits)
			r.Set(core.FieldWeight, sg.Weight)
			// active once approved; a pending phrase is never looked for
			r.Set(core.FieldIsActive, true)
			// the error names the field, never the phrase
			if err := tx.SaveWithContext(ctx, r); err != nil {
				return fmt.Errorf("failed to save a suggested phrase: %w", err)
			}
		}
		return nil
	})
}

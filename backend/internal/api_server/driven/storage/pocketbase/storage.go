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
		core.FieldIsActive+" = true",
		"", 0, 0,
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

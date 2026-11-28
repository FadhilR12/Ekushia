package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	"github.com/ghazlabs/ekushia/backend/internal/shared/utils"
)

// maxPageText caps the fetched page text that is scanned.
const maxPageText = 200_000

// ContactRetention is how long a report keeps its contact (PRD, Security).
const ContactRetention = 90 * 24 * time.Hour

type Service interface {
	// Check recommends how careful the reader should be with what they
	// pasted. The input is never stored or logged.
	Check(ctx context.Context, req CheckRequest) (*CheckResult, error)
	// Report stores a member's report. It is never shown to the public.
	Report(ctx context.Context, req ReportRequest) error
	// ClearOldContacts blanks the contacts of the reports older than
	// ContactRetention.
	ClearOldContacts(ctx context.Context) error
	// RecomputeWeights suggests new phrases from the counted reports, then
	// learns the weight of every keyword from them. The override set by the
	// team is left alone and still wins.
	RecomputeWeights(ctx context.Context) (*WeightsResult, error)
}

// WeightsResult is what a weight recompute changed.
type WeightsResult struct {
	// Keywords is how many keywords were written.
	Keywords int
	// Learned is how many of them are contained in at least one counted
	// report, so their weight comes from the reports.
	Learned int
	// Suggested is how many new phrases were suggested for the team.
	Suggested int
	At        time.Time
}

type ServiceConfig struct {
	Storage     Storage     `validate:"required"`
	PageFetcher PageFetcher `validate:"required"`
	// ReporterSalt salts the hash of the reporter's IP and user agent.
	ReporterSalt string `validate:"required"`
	// Now returns the current time, time.Now when nil.
	Now func() time.Time
	// Logger logs the failures that don't fail the check, slog.Default when
	// nil.
	Logger *slog.Logger
}

func NewService(cfg ServiceConfig) (Service, error) {
	err := utils.ValidateStruct(cfg)
	if err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	return &service{ServiceConfig: cfg}, nil
}

type service struct {
	ServiceConfig
}

func (s *service) Check(ctx context.Context, req CheckRequest) (*CheckResult, error) {
	raw, err := req.validate()
	if err != nil {
		return nil, err
	}
	input := normalize(raw)
	ex := extract(input)

	// the page of the first link adds its visible text; a page that can't
	// be read leaves the link text only
	var page string
	if len(ex.URLs) > 0 {
		text, err := s.PageFetcher.Fetch(ctx, ex.URLs[0])
		if err != nil {
			// the error carries the link, which is part of the input and
			// must not be logged
			s.Logger.Info("failed to fetch the linked page, checking the pasted text only")
		} else {
			page = normalize(text)
			if len(page) > maxPageText {
				page = page[:maxPageText]
			}
		}
	}

	keywords, err := s.Storage.ListActiveKeywords(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list the keywords: %w", err)
	}
	platforms, err := s.Storage.ListPlatforms(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list the platforms: %w", err)
	}

	found := findKeywords(input, page, keywords)
	platform := recognizePlatform(input, ex, platforms)

	var stats *ReportStats
	if platform != nil {
		st, err := s.Storage.GetReportStats(ctx, platform.ID, s.Now().Add(-ReportWindow))
		if err != nil {
			return nil, fmt.Errorf("failed to count the reports of %v: %w", platform.Name, err)
		}
		stats = &st
	}

	tier := decideTier(found, stats)
	result := buildResult(tier, found, platform, stats)

	day := s.Now().UTC().Format(time.DateOnly)
	err = s.Storage.IncrementCheckStat(ctx, day, tier)
	if err != nil {
		s.Logger.Error("failed to count the check", "err", err, "day", day, "tier", tier)
	}
	return &result, nil
}

func (s *service) Report(ctx context.Context, req ReportRequest) error {
	report, err := req.validate()
	if err != nil {
		return err
	}

	platforms, err := s.Storage.ListPlatforms(ctx)
	if err != nil {
		return fmt.Errorf("failed to list the platforms: %w", err)
	}
	text := normalize(report.PlatformName + " " + report.Link)
	if p := recognizePlatform(text, extract(text), platforms); p != nil {
		report.PlatformID = p.ID
	}
	report.ReporterHash = s.reporterHash(req.ReporterIP, req.UserAgent)
	report.IsCounted = true

	// the error never carries the report fields, only the storage failure
	err = s.Storage.CreateReport(ctx, report)
	if err != nil {
		return fmt.Errorf("failed to store the report: %w", err)
	}
	return nil
}

// reporterHash hashes the IP and user agent with the salt, so the raw IP is
// never stored.
func (s *service) reporterHash(ip, userAgent string) string {
	sum := sha256.Sum256([]byte(s.ReporterSalt + "\n" + ip + "\n" + userAgent))
	return hex.EncodeToString(sum[:])
}

func (s *service) ClearOldContacts(ctx context.Context) error {
	n, err := s.Storage.ClearContactsBefore(ctx, s.Now().UTC().Add(-ContactRetention))
	if err != nil {
		return fmt.Errorf("failed to clear the old contacts: %w", err)
	}
	s.Logger.Info("cleared the old report contacts", "count", n)
	return nil
}

func (s *service) RecomputeWeights(ctx context.Context) (*WeightsResult, error) {
	keywords, err := s.Storage.ListKeywords(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list the keywords: %w", err)
	}
	reports, err := s.Storage.ListCountedReports(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list the counted reports: %w", err)
	}
	platforms, err := s.Storage.ListPlatforms(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list the platforms: %w", err)
	}

	// the suggestions are stored first, so their weights are learned in the
	// same run
	suggestions := suggestPhrases(reports, keywords, platforms)
	if len(suggestions) > 0 {
		err = s.Storage.CreateSuggestions(ctx, suggestions)
		if err != nil {
			return nil, fmt.Errorf("failed to store the suggested phrases: %w", err)
		}
		keywords, err = s.Storage.ListKeywords(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list the keywords: %w", err)
		}
	}

	weights := computeWeights(keywords, reports)
	at := s.Now().UTC()
	err = s.Storage.UpdateKeywordWeights(ctx, weights, at)
	if err != nil {
		return nil, fmt.Errorf("failed to update the keyword weights: %w", err)
	}

	res := &WeightsResult{Keywords: len(weights), Suggested: len(suggestions), At: at}
	for _, w := range weights {
		if w.BadHits+w.OtherHits > 0 {
			res.Learned++
		}
	}
	// counts only: the phrases come from the reports' texts
	s.Logger.Info("recomputed the keyword weights",
		"keywords", res.Keywords, "learned", res.Learned, "suggested", res.Suggested, "reports", len(reports))
	return res, nil
}

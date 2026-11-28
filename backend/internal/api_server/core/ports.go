package core

import (
	"context"
	"time"
)

// Storage reads the seed lists and the reports, and keeps the daily counters.
// The checked input itself is never stored.
type Storage interface {
	// ListActiveKeywords returns the approved red-flag phrases the team keeps
	// active: the ones a check looks for.
	ListActiveKeywords(ctx context.Context) ([]Keyword, error)
	// ListPlatforms returns every known platform.
	ListPlatforms(ctx context.Context) ([]Platform, error)
	// GetReportStats counts the counted reports about the platform created
	// at or after since, keeping only the latest report of each reporter.
	GetReportStats(ctx context.Context, platformID string, since time.Time) (ReportStats, error)
	// IncrementCheckStat adds one check to the counter of the day (YYYY-MM-DD,
	// UTC) and tier.
	IncrementCheckStat(ctx context.Context, day string, tier Tier) error
	// CreateReport stores a member's report.
	CreateReport(ctx context.Context, report Report) error
	// ClearContactsBefore blanks the contact of the reports created before
	// cutoff and returns how many were cleared.
	ClearContactsBefore(ctx context.Context, cutoff time.Time) (int, error)
	// ListKeywords returns every red-flag phrase, inactive, suggested and
	// rejected ones too, so their weights stay current and a rejected
	// phrase is never suggested again.
	ListKeywords(ctx context.Context) ([]Keyword, error)
	// ListCountedReports returns the reports the team keeps counted, newest
	// first.
	ListCountedReports(ctx context.Context) ([]Report, error)
	// UpdateKeywordWeights writes the hit counts and learned weights of the
	// keywords, all or none, stamped with at.
	UpdateKeywordWeights(ctx context.Context, weights []KeywordWeight, at time.Time) error
	// CreateSuggestions stores phrases suggested from the reports as pending,
	// for the team to approve or reject.
	CreateSuggestions(ctx context.Context, suggestions []Suggestion) error
}

// PageFetcher reads the visible text of a vacancy page.
type PageFetcher interface {
	// Fetch returns the visible text of the page. It refuses private
	// addresses and gives up after a short timeout or a size cap.
	Fetch(ctx context.Context, url string) (string, error)
}

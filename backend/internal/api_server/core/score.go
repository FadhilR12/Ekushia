package core

import "time"

// The score measures how much caution is warranted: higher means more
// caution (PRD, Recommendation).
const (
	cautionThreshold  = 3.0
	positiveThreshold = 1.0
	// minReports is the number of counted reports a platform needs before
	// its reports count in the score.
	minReports = 3

	// The positive tier ("Boleh lanjut") needs clear community evidence:
	// enough recent reports, mostly paid and rarely not paid. A contested
	// platform stays "Periksa dulu".
	positiveMinReports    = 10
	positiveMinSharePaid  = 0.7
	positiveMaxShareNotPd = 0.15
)

// ReportWindow is how far back reports count: a platform can change.
const ReportWindow = 365 * 24 * time.Hour

// textOnlyMaxScore is the keyword score under which a text with no
// community verdict is "Boleh lanjut": 30% of the caution threshold. Every
// phrase weighs at least 1.0, so it means no red flag was found.
const textOnlyMaxScore = 0.3 * cautionThreshold

// keywordScore sums the weights of the phrases found, each once.
func keywordScore(found []match) float64 {
	var s float64
	for _, m := range found {
		s += m.Keyword.EffectiveWeight()
	}
	return s
}

// communityTerm moves the score by the reports about a recognized platform
// with enough reports: more not-paid reports add caution, more paid ones
// remove it.
func communityTerm(stats *ReportStats) float64 {
	if stats == nil || stats.Total() < minReports {
		return 0
	}
	return 2*stats.ShareNotPaid() - 2*stats.SharePaid()
}

// score is the keyword score plus the community term.
func score(found []match, stats *ReportStats) float64 {
	return keywordScore(found) + communityTerm(stats)
}

// decideTier applies the tier rules (PRD, Tiers):
//   - caution: score ≥ 3;
//   - a platform with enough recent reports: the community decides, positive
//     only when its members clearly get paid, else mixed;
//   - otherwise the text decides: positive when the keyword score stays under
//     30% of the caution threshold and the few reports, if any, don't lean to
//     not paid; else mixed.
func decideTier(found []match, stats *ReportStats) Tier {
	s := score(found, stats)
	switch {
	case s >= cautionThreshold:
		return TierCaution
	case hasCommunityVerdict(stats):
		if s < positiveThreshold && clearlyPaid(stats) {
			return TierPositive
		}
		return TierMixed
	case keywordScore(found) < textOnlyMaxScore && communityTerm(stats) <= 0:
		return TierPositive
	default:
		return TierMixed
	}
}

// hasCommunityVerdict reports whether the platform has enough recent reports
// for the community to decide over the text.
func hasCommunityVerdict(stats *ReportStats) bool {
	return stats != nil && stats.Total() >= positiveMinReports
}

// clearlyPaid reports whether the recent reports show that members get paid.
func clearlyPaid(stats *ReportStats) bool {
	return hasCommunityVerdict(stats) &&
		stats.SharePaid() >= positiveMinSharePaid &&
		stats.ShareNotPaid() <= positiveMaxShareNotPd
}

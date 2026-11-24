package core

// The score measures how much caution is warranted: higher means more
// caution (PRD, Recommendation).
const (
	cautionThreshold  = 3.0
	positiveThreshold = 1.0
	// minReports is the number of counted reports a platform needs before
	// its reports count in the score.
	minReports = 3
	// minSharePaid is the share of paid reports a positive tier needs.
	minSharePaid = 0.6
)

// score sums the weights of the phrases found, each once, plus the community
// term of a recognized platform with enough reports.
func score(found []match, stats *ReportStats) float64 {
	var s float64
	for _, m := range found {
		s += m.Keyword.EffectiveWeight()
	}
	if stats != nil && stats.Total() >= minReports {
		s += 2*stats.ShareNotPaid() - 2*stats.SharePaid()
	}
	return s
}

// decideTier applies the tier rules. No signal is not a green light: the
// positive tier needs community evidence.
func decideTier(s float64, stats *ReportStats) Tier {
	switch {
	case s >= cautionThreshold:
		return TierCaution
	case s < positiveThreshold && stats != nil && stats.Total() >= minReports && stats.SharePaid() >= minSharePaid:
		return TierPositive
	default:
		return TierMixed
	}
}


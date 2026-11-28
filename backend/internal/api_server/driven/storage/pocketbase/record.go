package pocketbase

import (
	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	pbcore "github.com/pocketbase/pocketbase/core"
)

// The PocketBase collections, their fields are named like the core.Field
// constants.
const (
	collectionPlatforms  = "platforms"
	collectionKeywords   = "keywords"
	collectionReports    = "reports"
	collectionCheckStats = "check_stats"
)

// toKeyword converts a keywords record to a keyword.
func toKeyword(r *pbcore.Record) core.Keyword {
	return core.Keyword{
		ID:             r.Id,
		Phrase:         r.GetString(core.FieldPhrase),
		Pattern:        core.Pattern(r.GetString(core.FieldPattern)),
		Review:         core.Review(r.GetString(core.FieldReview)),
		Weight:         r.GetFloat(core.FieldWeight),
		WeightOverride: r.GetFloat(core.FieldWeightOverride),
		IsActive:       r.GetBool(core.FieldIsActive),
	}
}

// toPlatform converts a platforms record to a platform.
func toPlatform(r *pbcore.Record) core.Platform {
	var aliases, domains, emailDomains []string
	_ = r.UnmarshalJSONField(core.FieldAliases, &aliases)
	_ = r.UnmarshalJSONField(core.FieldDomains, &domains)
	_ = r.UnmarshalJSONField(core.FieldEmailDomains, &emailDomains)
	return core.Platform{
		ID:           r.Id,
		Name:         r.GetString(core.FieldName),
		Aliases:      aliases,
		Domains:      domains,
		EmailDomains: emailDomains,
	}
}

// toReport converts a reports record to a report. The contact is left out:
// nothing in the core reads it.
func toReport(r *pbcore.Record) core.Report {
	raw := r.GetStringSlice(core.FieldPatterns)
	patterns := make([]core.Pattern, 0, len(raw))
	for _, p := range raw {
		patterns = append(patterns, core.Pattern(p))
	}
	return core.Report{
		PlatformName: r.GetString(core.FieldPlatformName),
		PlatformID:   r.GetString(core.FieldPlatform),
		Link:         r.GetString(core.FieldLink),
		ReceivedText: r.GetString(core.FieldReceivedText),
		Outcome:      core.Outcome(r.GetString(core.FieldOutcome)),
		Patterns:     patterns,
		OtherFlag:    r.GetString(core.FieldOtherFlag),
		Story:        r.GetString(core.FieldStory),
		ReporterHash: r.GetString(core.FieldReporterHash),
		IsCounted:    r.GetBool(core.FieldIsCounted),
	}
}

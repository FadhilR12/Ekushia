// Package command holds the extra CLI commands of the API Server. Like the
// migrations, it is not hexagonal: it writes the records directly.
package command

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	"github.com/pocketbase/dbx"
	pbcore "github.com/pocketbase/pocketbase/core"
	"github.com/spf13/cobra"
)

const (
	collectionPlatforms = "platforms"
	collectionKeywords  = "keywords"
	collectionReports   = "reports"

	// sampleReporterPrefix marks the sample reports. They let the local
	// stack show every tier and MUST be deleted before launch:
	// `api_server seed --remove-samples`.
	sampleReporterPrefix = "sample-"
)

// seedJSON holds the platforms and the red-flag phrases, in Indonesian and
// English, plus the sample reports. The phrases come from the community data
// (docs/data/legitimacy-messages.*) and the curated indicators
// (docs/data/remote-job-scam-indicators.json, see
// docs/data/keyword-curation.md). A group's weight is the starting weight
// from its severity: critical 3, high 2, medium 1.
//
//go:embed seed.json
var seedJSON []byte

type seedFile struct {
	Platforms []struct {
		Name         string   `json:"name"`
		Aliases      []string `json:"aliases"`
		Domains      []string `json:"domains"`
		EmailDomains []string `json:"email_domains"`
	} `json:"platforms"`
	Keywords []struct {
		Pattern string   `json:"pattern"`
		Weight  float64  `json:"weight"`
		Source  string   `json:"source"`
		Phrases []string `json:"phrases"`
	} `json:"keywords"`
	SampleReports []struct {
		Platform string `json:"platform"`
		Outcome  string `json:"outcome"`
		Count    int    `json:"count"`
	} `json:"sample_reports"`
}

// NewSeedCommand returns the `seed` command, run by the entrypoint when
// SEED_DATA=true.
func NewSeedCommand(app pbcore.App) *cobra.Command {
	var removeSamples bool
	cmd := &cobra.Command{
		Use:   "seed",
		Short: "Seeds the platforms, the red-flag phrases and the sample reports",
		RunE: func(cmd *cobra.Command, args []string) error {
			if removeSamples {
				return deleteSampleReports(app)
			}
			return seed(app)
		},
	}
	cmd.Flags().BoolVar(&removeSamples, "remove-samples", false, "only delete the sample reports")
	return cmd
}

// seed adds the platforms and phrases that are missing, updates the seeded
// phrases nobody has touched yet, and replaces the sample reports.
func seed(app pbcore.App) error {
	var f seedFile
	err := json.Unmarshal(seedJSON, &f)
	if err != nil {
		return fmt.Errorf("failed to read the seed file: %w", err)
	}

	return app.RunInTransaction(func(txApp pbcore.App) error {
		platformIDs := map[string]string{}
		platforms, err := txApp.FindCollectionByNameOrId(collectionPlatforms)
		if err != nil {
			return fmt.Errorf("failed to find the platforms collection: %w", err)
		}
		for _, p := range f.Platforms {
			r, _ := txApp.FindFirstRecordByData(collectionPlatforms, core.FieldName, p.Name)
			if r == nil {
				r = pbcore.NewRecord(platforms)
				r.Set(core.FieldName, p.Name)
				r.Set(core.FieldAliases, p.Aliases)
				r.Set(core.FieldDomains, p.Domains)
				r.Set(core.FieldEmailDomains, p.EmailDomains)
				if err := txApp.Save(r); err != nil {
					return fmt.Errorf("failed to save the platform %v: %w", p.Name, err)
				}
			}
			platformIDs[p.Name] = r.Id
		}

		keywords, err := txApp.FindCollectionByNameOrId(collectionKeywords)
		if err != nil {
			return fmt.Errorf("failed to find the keywords collection: %w", err)
		}
		for _, group := range f.Keywords {
			for _, phrase := range group.Phrases {
				phrase = strings.ToLower(strings.TrimSpace(phrase))
				r, _ := txApp.FindFirstRecordByData(collectionKeywords, core.FieldPhrase, phrase)
				if r == nil {
					r = pbcore.NewRecord(keywords)
					r.Set(core.FieldPhrase, phrase)
					r.Set(core.FieldIsActive, true)
				} else if !untouched(r) {
					// the team or the weight job owns it now
					continue
				}
				r.Set(core.FieldPattern, group.Pattern)
				r.Set(core.FieldReview, string(core.ReviewApproved))
				r.Set(core.FieldSource, group.Source)
				r.Set(core.FieldWeight, group.Weight)
				if err := txApp.Save(r); err != nil {
					return fmt.Errorf("failed to save the phrase %q: %w", phrase, err)
				}
			}
		}

		if err := deleteSampleReports(txApp); err != nil {
			return err
		}
		reports, err := txApp.FindCollectionByNameOrId(collectionReports)
		if err != nil {
			return fmt.Errorf("failed to find the reports collection: %w", err)
		}
		n := 0
		for _, s := range f.SampleReports {
			for i := 0; i < s.Count; i++ {
				n++
				r := pbcore.NewRecord(reports)
				r.Set(core.FieldPlatformName, s.Platform)
				r.Set(core.FieldPlatform, platformIDs[s.Platform])
				r.Set(core.FieldOutcome, s.Outcome)
				r.Set(core.FieldStory, "Contoh laporan untuk pengembangan lokal. Hapus sebelum rilis.")
				r.Set(core.FieldConsent, true)
				r.Set(core.FieldReporterHash, fmt.Sprintf("%s%02d", sampleReporterPrefix, n))
				r.Set(core.FieldIsCounted, true)
				if err := txApp.Save(r); err != nil {
					return fmt.Errorf("failed to save a sample report: %w", err)
				}
			}
		}
		return nil
	})
}

// untouched reports whether the phrase still has its seed values: no report
// counted it and the team set no override.
func untouched(r *pbcore.Record) bool {
	return r.GetInt(core.FieldBadHits) == 0 && r.GetInt(core.FieldOtherHits) == 0 &&
		r.GetFloat(core.FieldWeightOverride) == 0
}

// deleteSampleReports deletes the reports written by the seed.
func deleteSampleReports(app pbcore.App) error {
	records, err := app.FindRecordsByFilter(
		collectionReports,
		core.FieldReporterHash+" ~ {:prefix}",
		"", 0, 0,
		dbx.Params{"prefix": sampleReporterPrefix + "%"},
	)
	if err != nil {
		return fmt.Errorf("failed to find the sample reports: %w", err)
	}
	for _, r := range records {
		if err := app.Delete(r); err != nil {
			return fmt.Errorf("failed to delete a sample report: %w", err)
		}
	}
	return nil
}

package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// The red-flag patterns added from docs/data/remote-job-scam-indicators.json.
// They are values of the select fields keywords.pattern and reports.patterns.
var (
	patternsV1 = []string{
		"pay_first", "sensitive_data", "run_code", "chat_only",
		"free_email", "sold_account", "fake_login",
	}
	patternsV2 = append(append([]string{}, patternsV1...),
		"fake_check", "task_scam", "money_mule", "too_good",
		"urgency", "unsolicited", "too_fast", "vague_job",
	)
)

func init() {
	m.Register(func(app core.App) error {
		return setPatternValues(app, patternsV2)
	}, func(app core.App) error {
		return setPatternValues(app, patternsV1)
	})
}

func setPatternValues(app core.App, values []string) error {
	keywords, err := app.FindCollectionByNameOrId("keywords")
	if err != nil {
		return err
	}
	if f, ok := keywords.Fields.GetByName("pattern").(*core.SelectField); ok {
		f.Values = values
	}
	if err := app.Save(keywords); err != nil {
		return err
	}

	reports, err := app.FindCollectionByNameOrId("reports")
	if err != nil {
		return err
	}
	if f, ok := reports.Fields.GetByName("patterns").(*core.SelectField); ok {
		f.Values = values
		f.MaxSelect = len(values)
	}
	return app.Save(reports)
}

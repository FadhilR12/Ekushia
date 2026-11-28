package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// reports.other_flag keeps what the member met that is not in the pattern
// list ("Hal lain" in the report form).
func init() {
	m.Register(func(app core.App) error {
		reports, err := app.FindCollectionByNameOrId("reports")
		if err != nil {
			return err
		}
		reports.Fields.Add(&core.TextField{Name: "other_flag", Max: 200})
		return app.Save(reports)
	}, func(app core.App) error {
		reports, err := app.FindCollectionByNameOrId("reports")
		if err != nil {
			return err
		}
		reports.Fields.RemoveByName("other_flag")
		return app.Save(reports)
	})
}

package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// The review state of the keywords: phrases suggested from the reports wait
// as pending until the team approves or rejects them; only approved ones
// are looked for in a check. Every phrase stored so far is approved. A
// suggestion may come without a pattern, so the pattern is no longer
// required by the schema; the hooks require it to approve.
func init() {
	m.Register(func(app core.App) error {
		keywords, err := app.FindCollectionByNameOrId("keywords")
		if err != nil {
			return err
		}
		keywords.Fields.Add(&core.SelectField{
			Name: "review", MaxSelect: 1, Values: []string{"pending", "approved", "rejected"},
		})
		if f, ok := keywords.Fields.GetByName("pattern").(*core.SelectField); ok {
			f.Required = false
		}
		keywords.AddIndex("idx_keywords_review", false, "review", "")
		if err := app.Save(keywords); err != nil {
			return err
		}
		_, err = app.DB().NewQuery("UPDATE {{keywords}} SET [[review]] = 'approved' WHERE [[review]] = ''").Execute()
		return err
	}, func(app core.App) error {
		// suggestions never approved can't keep their place without a review
		if _, err := app.DB().NewQuery("DELETE FROM {{keywords}} WHERE [[review]] != 'approved'").Execute(); err != nil {
			return err
		}
		keywords, err := app.FindCollectionByNameOrId("keywords")
		if err != nil {
			return err
		}
		keywords.RemoveIndex("idx_keywords_review")
		keywords.Fields.RemoveByName("review")
		if f, ok := keywords.Fields.GetByName("pattern").(*core.SelectField); ok {
			f.Required = true
		}
		return app.Save(keywords)
	})
}

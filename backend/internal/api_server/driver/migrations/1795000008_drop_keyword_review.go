package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Phrase suggestions were dropped: the team manages the red-flag phrases by
// hand again. This removes what 1795000007 added: the suggestions that were
// never approved, the review field, and the optional pattern.
func init() {
	m.Register(func(app core.App) error {
		keywords, err := app.FindCollectionByNameOrId("keywords")
		if err != nil {
			return err
		}
		if keywords.Fields.GetByName("review") != nil {
			_, err = app.DB().NewQuery("DELETE FROM {{keywords}} WHERE [[review]] != 'approved'").Execute()
			if err != nil {
				return err
			}
		}
		keywords.RemoveIndex("idx_keywords_review")
		keywords.Fields.RemoveByName("review")
		if f, ok := keywords.Fields.GetByName("pattern").(*core.SelectField); ok {
			f.Required = true
		}
		return app.Save(keywords)
	}, func(app core.App) error {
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
		_, err = app.DB().NewQuery("UPDATE {{keywords}} SET [[review]] = 'approved'").Execute()
		return err
	})
}

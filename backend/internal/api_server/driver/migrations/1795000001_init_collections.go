package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// The collections of docs/db_schema.dbml. Every API rule is nil, so only
// superusers (the team, in the dashboard) can read or write them; the public
// web only calls the API Server's custom routes.
func init() {
	m.Register(func(app core.App) error {
		patterns := []string{
			"pay_first", "sensitive_data", "run_code", "chat_only",
			"free_email", "sold_account", "fake_login",
		}

		platforms := core.NewBaseCollection("platforms")
		platforms.Fields.Add(
			&core.TextField{Name: "name", Required: true, Max: 80, Presentable: true},
			&core.JSONField{Name: "aliases"},
			&core.JSONField{Name: "domains"},
			&core.JSONField{Name: "email_domains"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		platforms.AddIndex("idx_platforms_name", true, "name", "")
		if err := app.Save(platforms); err != nil {
			return err
		}

		keywords := core.NewBaseCollection("keywords")
		keywords.Fields.Add(
			&core.TextField{Name: "phrase", Required: true, Max: 120, Presentable: true},
			&core.SelectField{Name: "pattern", Required: true, MaxSelect: 1, Values: patterns},
			&core.TextField{Name: "source", Max: 200},
			&core.NumberField{Name: "bad_hits", OnlyInt: true, Min: types.Pointer(0.0)},
			&core.NumberField{Name: "other_hits", OnlyInt: true, Min: types.Pointer(0.0)},
			&core.NumberField{Name: "weight", Min: types.Pointer(0.0), Max: types.Pointer(3.0)},
			// zero means unset; to silence a phrase turn is_active off
			&core.NumberField{Name: "weight_override", Min: types.Pointer(0.0), Max: types.Pointer(3.0)},
			&core.BoolField{Name: "is_active"},
			&core.DateField{Name: "weights_updated_at"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		keywords.AddIndex("idx_keywords_phrase", true, "phrase", "")
		if err := app.Save(keywords); err != nil {
			return err
		}

		reports := core.NewBaseCollection("reports")
		reports.Fields.Add(
			&core.TextField{Name: "platform_name", Required: true, Min: 2, Max: 80, Presentable: true},
			&core.RelationField{Name: "platform", CollectionId: platforms.Id, MaxSelect: 1},
			&core.TextField{Name: "link", Max: 300},
			&core.TextField{Name: "received_text", Max: 3000},
			&core.SelectField{Name: "outcome", Required: true, MaxSelect: 1,
				Values: []string{"paid", "not_paid", "in_process", "stopped"}},
			&core.SelectField{Name: "patterns", MaxSelect: len(patterns), Values: patterns},
			&core.TextField{Name: "story", Required: true, Min: 30, Max: 2000},
			// WhatsApp or email, deleted 90 days after created
			&core.TextField{Name: "contact", Max: 120},
			&core.BoolField{Name: "consent", Required: true},
			// salted hash of IP + user agent, the raw IP is never stored
			&core.TextField{Name: "reporter_hash", Required: true, Max: 128},
			// the server sets true on create; the team unticks spam,
			// duplicates and reports about a person
			&core.BoolField{Name: "is_counted"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		reports.AddIndex("idx_reports_platform_name", false, "platform_name", "")
		reports.AddIndex("idx_reports_reporter_platform", false, "reporter_hash, platform_name", "")
		reports.AddIndex("idx_reports_platform", false, "platform", "")
		if err := app.Save(reports); err != nil {
			return err
		}

		checkStats := core.NewBaseCollection("check_stats")
		checkStats.Fields.Add(
			&core.TextField{Name: "day", Required: true, Pattern: `^\d{4}-\d{2}-\d{2}$`, Presentable: true},
			&core.SelectField{Name: "tier", Required: true, MaxSelect: 1,
				Values: []string{"positive", "mixed", "caution"}},
			&core.NumberField{Name: "count", OnlyInt: true, Min: types.Pointer(0.0)},
		)
		checkStats.AddIndex("idx_check_stats_day_tier", true, "day, tier", "")
		return app.Save(checkStats)
	}, func(app core.App) error {
		for _, name := range []string{"check_stats", "reports", "keywords", "platforms"} {
			c, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				continue
			}
			if err := app.Delete(c); err != nil {
				return err
			}
		}
		return nil
	})
}

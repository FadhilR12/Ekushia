package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

const labelRecompute = "POST /api/admin/weights/recompute"

// The rate limit of the admin panel's weight recompute.
func init() {
	m.Register(func(app core.App) error {
		settings := app.Settings()
		settings.RateLimits.Rules = append(settings.RateLimits.Rules,
			core.RateLimitRule{Label: labelRecompute, MaxRequests: 10, Duration: 60},
		)
		return app.Save(settings)
	}, func(app core.App) error {
		settings := app.Settings()
		rules := settings.RateLimits.Rules[:0]
		for _, r := range settings.RateLimits.Rules {
			if r.Label != labelRecompute {
				rules = append(rules, r)
			}
		}
		settings.RateLimits.Rules = rules
		return app.Save(settings)
	})
}

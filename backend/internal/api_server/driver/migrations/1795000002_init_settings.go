package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// The rate limits of the public routes (PRD, API) and the trusted proxy
// header. The public web calls the API Server from its own server and sends
// the reader's IP in X-Forwarded-For, so the limits count readers, not the
// public web. The API Server must not be reachable from the internet
// directly, or a caller could set the header itself.
func init() {
	m.Register(func(app core.App) error {
		settings := app.Settings()
		settings.Meta.AppName = "Ekushia"

		settings.TrustedProxy.Headers = []string{"X-Forwarded-For"}
		settings.TrustedProxy.UseLeftmostIP = false

		settings.RateLimits.Enabled = true
		settings.RateLimits.Rules = append(settings.RateLimits.Rules,
			core.RateLimitRule{Label: "POST /api/check", MaxRequests: 30, Duration: 3600},
			core.RateLimitRule{Label: "POST /api/reports", MaxRequests: 5, Duration: 3600},
		)
		return app.Save(settings)
	}, func(app core.App) error {
		settings := app.Settings()
		settings.TrustedProxy.Headers = nil
		rules := settings.RateLimits.Rules[:0]
		for _, r := range settings.RateLimits.Rules {
			if r.Label != "POST /api/check" && r.Label != "POST /api/reports" {
				rules = append(rules, r)
			}
		}
		settings.RateLimits.Rules = rules
		return app.Save(settings)
	})
}

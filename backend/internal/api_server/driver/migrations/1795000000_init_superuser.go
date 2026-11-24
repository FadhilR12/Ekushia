package migrations

import (
	"os"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

const (
	envKeySuperuserEmail = "SUPERUSER_EMAIL"
	envKeySuperuserPass  = "SUPERUSER_PASS"
)

// The initial superuser comes from the env. The migration runs once, so a
// later password change is made from the dashboard or with
// `api_server superuser upsert`.
func init() {
	m.Register(func(app core.App) error {
		email := os.Getenv(envKeySuperuserEmail)
		pass := os.Getenv(envKeySuperuserPass)
		if email == "" || pass == "" {
			// the dashboard asks to create the first superuser instead
			return nil
		}

		superusers, err := app.FindCollectionByNameOrId(core.CollectionNameSuperusers)
		if err != nil {
			return err
		}
		record := core.NewRecord(superusers)
		record.SetEmail(email)
		record.SetPassword(pass)
		return app.Save(record)
	}, func(app core.App) error {
		email := os.Getenv(envKeySuperuserEmail)
		if email == "" {
			return nil
		}

		record, err := app.FindAuthRecordByEmail(core.CollectionNameSuperusers, email)
		if err != nil {
			// already removed
			return nil
		}
		return app.Delete(record)
	})
}

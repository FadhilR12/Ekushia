package migrations

import (
	"os"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

const (
	envKeyAdminEmail = "ADMIN_EMAIL"
	envKeyAdminPass  = "ADMIN_PASS"
)

// isAdmin is the API rule that lets the admin panel's team accounts through.
// The public web still only calls the API Server's custom routes.
const isAdmin = `@request.auth.collectionName = "admins"`

// The admins auth collection used by the admin panel, the first admin from
// the env, and the API rules that let admins read the reports and edit the
// keywords. Which fields an admin may change is checked by the record hooks
// in the driver, not here. Later admins are created by a superuser in the
// dashboard.
func init() {
	m.Register(func(app core.App) error {
		admins := core.NewAuthCollection("admins")
		self := "id = @request.auth.id"
		admins.ListRule = &self
		admins.ViewRule = &self
		admins.CreateRule = nil
		admins.UpdateRule = nil
		admins.DeleteRule = nil
		admins.OAuth2.Enabled = false
		if err := app.Save(admins); err != nil {
			return err
		}

		rules := map[string]struct{ list, create, update bool }{
			"reports":     {list: true, update: true},
			"keywords":    {list: true, create: true, update: true},
			"check_stats": {list: true},
			// only so the report list can show the recognized platform
			"platforms": {list: true},
		}
		for name, r := range rules {
			c, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			rule := isAdmin
			if r.list {
				c.ListRule, c.ViewRule = &rule, &rule
			}
			if r.create {
				c.CreateRule = &rule
			}
			if r.update {
				c.UpdateRule = &rule
			}
			if err := app.Save(c); err != nil {
				return err
			}
		}

		email := os.Getenv(envKeyAdminEmail)
		pass := os.Getenv(envKeyAdminPass)
		if email == "" || pass == "" {
			// a superuser creates the first admin in the dashboard instead
			return nil
		}
		record := core.NewRecord(admins)
		record.SetEmail(email)
		record.SetPassword(pass)
		record.SetVerified(true)
		return app.Save(record)
	}, func(app core.App) error {
		for _, name := range []string{"reports", "keywords", "check_stats", "platforms"} {
			c, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			c.ListRule, c.ViewRule, c.CreateRule, c.UpdateRule = nil, nil, nil, nil
			if err := app.Save(c); err != nil {
				return err
			}
		}
		admins, err := app.FindCollectionByNameOrId("admins")
		if err != nil {
			// already removed
			return nil
		}
		return app.Delete(admins)
	})
}

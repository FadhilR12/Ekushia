package driver

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	"github.com/ghazlabs/ekushia/backend/internal/api_server/driver/command"
	_ "github.com/ghazlabs/ekushia/backend/internal/api_server/driver/migrations"
	"github.com/ghazlabs/ekushia/backend/internal/shared/utils"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	pbcore "github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"
)

// migrationsDir is where the migrations generated from the dashboard are
// written during `go run`.
const migrationsDir = "internal/api_server/driver/migrations"

// API drives the core service from PocketBase: the public check and report
// routes, the admin panel's hooks and recompute route, and the jobs. No
// collection is publicly readable; the team uses the admin panel, signed in
// as an admins record.
type API struct {
	APIConfig
}

type APIConfig struct {
	App     *pocketbase.PocketBase `validate:"required"`
	Service core.Service           `validate:"required"`
}

// NewAPI registers the migrations, the seed command and the routes on the
// PocketBase app.
func NewAPI(cfg APIConfig) (*API, error) {
	err := utils.ValidateStruct(cfg)
	if err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	// schema changes made in the dashboard during `go run` are written as
	// migration files
	isGoRun := strings.HasPrefix(os.Args[0], os.TempDir())
	migratecmd.MustRegister(cfg.App, cfg.App.RootCmd, migratecmd.Config{
		TemplateLang: migratecmd.TemplateLangGo,
		Automigrate:  isGoRun,
		Dir:          migrationsDir,
	})

	// `api_server seed` fills the local stack with the seed lists and the
	// sample reports
	cfg.App.RootCmd.AddCommand(command.NewSeedCommand(cfg.App))

	a := &API{APIConfig: cfg}
	a.bind(cfg.App)

	return a, nil
}

// Start runs the PocketBase app and blocks until it stops.
func (a *API) Start() error {
	return a.App.Start()
}

// bind registers the custom routes and the cron jobs. The rate limits of the
// routes are PocketBase settings, see the settings migration.
func (a *API) bind(app pbcore.App) {
	app.OnServe().BindFunc(func(se *pbcore.ServeEvent) error {
		se.Router.POST("/api/check", a.serveCheck)
		se.Router.POST("/api/reports", a.serveReport)
		se.Router.POST("/api/admin/weights/recompute", a.serveRecomputeWeights).
			Bind(apis.RequireAuth(collectionAdmins))
		return se.Next()
	})

	a.bindAdminHooks(app)

	// the weights are learned from the counted reports every hour (PRD,
	// Weight from frequency), and after each admin edit that changes them
	app.Cron().MustAdd("recompute_weights", "0 * * * *", func() {
		_, err := a.Service.RecomputeWeights(context.Background())
		if err != nil {
			app.Logger().Error("failed to recompute the keyword weights", "err", err)
		}
	})

	// contacts are deleted 90 days after the report, checked daily (UTC)
	app.Cron().MustAdd("clear_old_contacts", "0 3 * * *", func() {
		err := a.Service.ClearOldContacts(context.Background())
		if err != nil {
			app.Logger().Error("failed to clear the old report contacts", "err", err)
		}
	})
}

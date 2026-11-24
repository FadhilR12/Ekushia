package main

import (
	"log"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	"github.com/ghazlabs/ekushia/backend/internal/api_server/driven/fetcher"
	pbstorage "github.com/ghazlabs/ekushia/backend/internal/api_server/driven/storage/pocketbase"
	"github.com/ghazlabs/ekushia/backend/internal/api_server/driver"
	"github.com/pocketbase/pocketbase"
)

// The env is read by PocketBase itself (serve flags) and by the migrations
// (SUPERUSER_EMAIL, SUPERUSER_PASS); this service has no env of its own yet.
func main() {
	// initialize pocketbase app, it is set up by the driver
	app := pocketbase.New()

	// initialize storage
	storage, err := pbstorage.NewStorage(pbstorage.StorageConfig{
		App: app,
	})
	if err != nil {
		log.Fatalf("failed to initialize storage: %v", err)
	}

	// initialize the page fetcher, public addresses only
	pageFetcher, err := fetcher.NewFetcher(fetcher.FetcherConfig{})
	if err != nil {
		log.Fatalf("failed to initialize the page fetcher: %v", err)
	}

	// initialize service
	svc, err := core.NewService(core.ServiceConfig{
		Storage:     storage,
		PageFetcher: pageFetcher,
	})
	if err != nil {
		log.Fatalf("failed to initialize service: %v", err)
	}

	// initialize api
	api, err := driver.NewAPI(driver.APIConfig{
		App:     app,
		Service: svc,
	})
	if err != nil {
		log.Fatalf("failed to initialize api: %v", err)
	}

	err = api.Start()
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

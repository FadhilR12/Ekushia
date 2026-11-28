package main

import (
	"log"
	"os"

	"github.com/ghazlabs/ekushia/backend/internal/api_server/core"
	"github.com/ghazlabs/ekushia/backend/internal/api_server/driven/fetcher"
	pbstorage "github.com/ghazlabs/ekushia/backend/internal/api_server/driven/storage/pocketbase"
	"github.com/ghazlabs/ekushia/backend/internal/api_server/driver"
	"github.com/pocketbase/pocketbase"
)

// The env is read by PocketBase itself (serve flags), by the migrations
// (SUPERUSER_EMAIL, SUPERUSER_PASS) and here: REPORTER_SALT salts the hash
// that counts one reporter once.
func main() {
	reporterSalt := os.Getenv("REPORTER_SALT")
	if reporterSalt == "" {
		log.Fatalf("REPORTER_SALT is required")
	}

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
		Storage:      storage,
		PageFetcher:  pageFetcher,
		ReporterSalt: reporterSalt,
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

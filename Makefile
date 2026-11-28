.PHONY: run stop test dev-api dev-web

# runs the API Server and the public web locally with the seed data
run:
	-docker compose -p ekushia_local -f ./deploy/local/docker-compose.yml down
	docker compose -p ekushia_local -f ./deploy/local/docker-compose.yml up --build --attach api_server --attach public_web

stop:
	docker compose -p ekushia_local -f ./deploy/local/docker-compose.yml down

test:
	cd backend && go test -short ./...

# the API Server without Docker, on :7988 with the seed data
dev-api: export REPORTER_SALT ?= local-dev-salt
# the first admin of the admin panel, created once by the admins migration
dev-api: export ADMIN_EMAIL ?= admin@ekushia.example
dev-api: export ADMIN_PASS ?= admin1234567
dev-api:
	cd backend && go run ./cmd/api_server migrate up && go run ./cmd/api_server seed && go run ./cmd/api_server serve --http=127.0.0.1:7988

# the public web dev server, against dev-api
dev-web:
	cd frontend/public_web && API_SERVER_URL=http://127.0.0.1:7988 npm run dev

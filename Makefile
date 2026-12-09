.PHONY: run stop deploy test dev-api dev-web dev-admin

# runs the API Server, the public web and the admin panel locally with the seed data
run:
	-docker compose -p ekushia_local -f ./deploy/local/docker-compose.yml down
	docker compose -p ekushia_local -f ./deploy/local/docker-compose.yml up --build --attach api_server --attach public_web --attach admin_panel

stop:
	docker compose -p ekushia_local -f ./deploy/local/docker-compose.yml down

deploy:
	-make stop
	docker compose -p ekushia_local -f ./deploy/local/docker-compose.yml up --build -d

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

# the admin panel dev server, against dev-api; sign in with ADMIN_EMAIL / ADMIN_PASS of dev-api
dev-admin:
	cd frontend/admin_panel && POCKETBASE_URL=http://127.0.0.1:7988 npm run dev -- --port 7987

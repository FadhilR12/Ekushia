.PHONY: run stop deploy test dev-api dev-web dev-admin

# runs the API Server, the public web and the admin panel locally with the seed data
run:
	-docker compose -p ekushia_local -f ./deploy/local/docker-compose.yml down
	docker compose -p ekushia_local -f ./deploy/local/docker-compose.yml up --build --attach api_server --attach public_web --attach admin_panel

stop:
	docker compose -p ekushia_local -f ./deploy/local/docker-compose.yml down

# runs the production stack on the VPS; needs deploy/production/.env, see its .env.example.
# The local stack is stopped only once the new images are built, it uses the same ports.
deploy:
	@test -f ./deploy/production/.env || { echo "deploy/production/.env is missing: copy .env.example and fill it in"; exit 1; }
	docker compose -f ./deploy/production/docker-compose.yml config --quiet
	docker compose -f ./deploy/production/docker-compose.yml build
	-$(MAKE) stop
	docker compose -f ./deploy/production/docker-compose.yml up -d
	docker compose -f ./deploy/production/docker-compose.yml ps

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

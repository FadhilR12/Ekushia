set -e

# SEED_DATA=true fills the database with the platforms, the red-flag phrases
# and the sample reports, for the local stack only. The seed runs outside
# serve, so the migrations are applied first.
if [ "${SEED_DATA:-false}" = "true" ]; then
	./api_server migrate up
	./api_server seed
fi

# serve applies the migrations, including the initial superuser from
# SUPERUSER_EMAIL and SUPERUSER_PASS and the first admin from ADMIN_EMAIL and
# ADMIN_PASS
exec ./api_server serve --http=0.0.0.0:${PORT:?PORT is required}

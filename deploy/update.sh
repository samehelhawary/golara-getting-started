#!/bin/sh
# Updates Porter on the server without downtime (episode 78). Run it in
# the project's folder, after getting the new version (git pull):
#
#   deploy/update.sh
#
# When the old version cannot work with the new version's migrations (a
# column renamed or dropped at once), update in maintenance mode instead:
# visitors get the maintenance page for the minute it takes.
#
#   deploy/update.sh --down
set -eu
down=no
[ "${1:-}" = --down ] && down=yes
prod() { docker compose -f compose.production.yaml --env-file .env.production "$@"; }

APP_VERSION="$(git describe --tags --always --dirty)"
export APP_VERSION
echo "Updating Porter to $APP_VERSION"

# 1. Build the new image. The running containers keep serving.
prod build web

# Maintenance mode: the state is in the cache (APP_MAINTENANCE_DRIVER=cache),
# so every web server sees it. /health stays reachable, so the new web
# server below can still turn healthy.
if [ $down = yes ]; then
	prod exec -T web /srv/app down --retry=60 --refresh=15
fi

# 2. Migrate with the new version while the old one still serves: each
#    migration must work with both (add a column first, use it in the
#    next version, drop the old one in a later one).
prod run --rm web migrate --force

# The proxy is not touched: reloading Caddy closes the connections that
# are open at that moment. After changing deploy/Caddyfile, reload it
# yourself at a quiet time:
#   prod exec proxy caddy reload --config /etc/caddy/Caddyfile

# 3. The web server, without a gap: a new container starts next to the
#    old one. Only when it is healthy does the old one stop: docker stop
#    sends SIGTERM, and it takes no new connection and finishes the
#    requests it has. The proxy sends new requests to the new one.
old=$(prod ps -q web)
prod up -d --no-deps --no-recreate --scale web=2 web
new=$(prod ps -q web | grep -v "$old")
tries=0
until [ "$(docker inspect -f '{{.State.Health.Status}}' "$new")" = healthy ]; do
	tries=$((tries + 1))
	if [ "$tries" -gt 60 ]; then
		echo "The new web server is not healthy: it is removed, the old one keeps serving." >&2
		docker logs --tail 20 "$new" >&2
		docker rm -f "$new" >/dev/null
		exit 1
	fi
	sleep 1
done
sleep 2 # the proxy looks the web servers up every second
docker stop -t 15 "$old" >/dev/null
docker rm "$old" >/dev/null

if [ $down = yes ]; then
	docker exec "$new" /srv/app up
fi

# 4. The other roles. The worker finishes its job and the scheduler its
#    run before they stop (stop_grace_period); browsers reconnect to the
#    WebSocket server by themselves; while the SSR server restarts, pages
#    wait BRIDGE_SSR_TIMEOUT, then the browser renders them.
prod up -d --no-deps worker scheduler websockets ssr

echo "Porter $APP_VERSION is live."

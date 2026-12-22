#!/usr/bin/env bash
# (Re)creates the legacy PHP reference: copies the source into ./app, starts
# the containers with an empty database and runs the installer. Rerunning it
# starts over from a fresh world.
#
#   LEGACY_SRC=/path/to/Travianz-Legacy tools/php-reference/setup.sh
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
src="${LEGACY_SRC:-$HOME/Downloads/Travianz-Legacy}"
[ -f "$src/dorf1.php" ] || { echo "no legacy source at $src (set LEGACY_SRC)" >&2; exit 1; }

cd "$here"
docker compose down --remove-orphans >/dev/null 2>&1 || true
mkdir -p app
rsync -a --delete --exclude=.git --exclude=analysis --exclude=analysis.tar.xz --exclude=.claude "$src/" app/
# Apache runs as www-data; the installer writes its config into the copy.
chmod -R a+rwX app
docker compose up -d --build --wait

cd "$here/../.."
go run ./tools/php-reference install
echo "PHP reference on http://127.0.0.1:8088/ (stop: docker compose -f tools/php-reference/docker-compose.yml down)"

#!/usr/bin/env bash
set -euo pipefail
umask 077
cd /opt/loki-pos
[[ ${1:-} =~ ^[0-9a-f]{40}$ ]]
exec 9>.deploy.lock
flock -n 9
test -s mysql-root-password
test -s .env.next
grep -qx 'APP_ENV=production' .env.next
grep -qx 'APP_DEBUG=false' .env.next
# Prevent accidental replacement of the production application/encryption and database keys.
if [[ -f .env ]]; then
  for key in APP_KEY DATABASE_URL MYSQL_PASSWORD; do
    [[ "$(grep "^$key=" .env)" == "$(grep "^$key=" .env.next)" ]] || { echo "Refusing unplanned rotation of $key"; exit 1; }
  done
fi
export POS_IMAGE="loki-pos:$1"
docker load -i loki-pos.tar.gz
docker image inspect "$POS_IMAGE" >/dev/null
mv .env.next .env
compose=(docker compose -f compose.production.yml)
"${compose[@]}" config --quiet
"${compose[@]}" up -d --wait db
# Quiesce writers before backup and migration. Never automatically reverse a database migration.
"${compose[@]}" stop app worker scheduler
mkdir -p backups
backup="backups/pre-$1-$(date -u +%Y%m%dT%H%M%SZ).sql.gz"
"${compose[@]}" exec -T db sh -ec 'MYSQL_PWD="$(cat /run/secrets/mysql_root_password)" exec mysqldump -uroot --single-transaction --no-tablespaces --databases lokipos' | gzip > "$backup"
gzip -t "$backup"
"${compose[@]}" run --rm --no-deps app migrate --force
# Seed only the known baseline catalogues on first installation, never the demo user.
if [[ ! -f .initialised ]]; then
  "${compose[@]}" run --rm --no-deps app db:seed plans --force
  "${compose[@]}" run --rm --no-deps app db:seed inventory --force
  touch .initialised
fi
"${compose[@]}" up -d --wait app worker scheduler
curl --fail --silent --show-error http://127.0.0.1:6000/up >/dev/null
curl --fail --silent --show-error http://127.0.0.1:6000/api/version >/dev/null
printf '%s\n' "$1" > .deployed-revision
rm -f loki-pos.tar.gz
echo "Healthy release $1 on port 6000"

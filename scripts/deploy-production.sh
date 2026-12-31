#!/usr/bin/env bash
set -euo pipefail
umask 077
cd /opt/loki-pos
[[ $# == 1 && ${1:-} =~ ^[0-9a-f]{40}$ ]]
exec 9>.deploy.lock
flock -n 9
test -s mysql-root-password
# The SSH user may upload artifacts only; it cannot edit this script or Compose.
# Read incoming files with the upload user's privileges, never as root.
runuser -u lokipos-deploy -- cat /opt/loki-pos/incoming/.env.next > .env.next
runuser -u lokipos-deploy -- cat /opt/loki-pos/incoming/loki-pos.tar.gz > loki-pos.tar.gz
test -s .env.next
# Refuse Compose, Docker or shell escape variables in the uploaded environment.
python3 - <<'ENV_CHECK'
import base64, re
from pathlib import Path
allowed = set("APP_NAME APP_ENV APP_DEBUG APP_KEY APP_URL DATABASE_URL MYSQL_PASSWORD SESSION_DRIVER SESSION_ENCRYPT CACHE_STORE QUEUE_CONNECTION DB_QUEUE FILESYSTEM_DISK INERTIA_SSR LOG_CHANNEL LOG_LEVEL BROADCAST_CONNECTION MAIL_MAILER MAIL_FROM_ADDRESS MAIL_FROM_NAME RESEND_API_KEY SMS_SENDER SMS_FROM TELNYX_KEY TELNYX_MESSAGING_PROFILE_ID OTEL_SDK_DISABLED INVENTORY_CLAMAV_ADDRESS".split())
seen = set()
values = {}
for line in Path(".env.next").read_text().splitlines():
    key, sep, value = line.partition("=")
    if not sep or key not in allowed or key in seen or "$" in value or chr(96) in value:
        raise SystemExit("Invalid or duplicate production setting")
    seen.add(key)
    values[key] = value
if not {"APP_KEY", "DATABASE_URL", "MYSQL_PASSWORD", "APP_ENV", "APP_DEBUG"} <= seen:
    raise SystemExit("Missing production configuration")
password = values["MYSQL_PASSWORD"]
if not re.fullmatch(r"[0-9a-f]{64}", password) or values["DATABASE_URL"] != f"mysql://lokipos:{password}@db:3306/lokipos":
    raise SystemExit("Database connection must target the dedicated POS database")
if not values["APP_KEY"].startswith("base64:") or len(base64.b64decode(values["APP_KEY"][7:], validate=True)) != 32:
    raise SystemExit("Invalid application key")
ENV_CHECK
grep -qx 'APP_ENV=production' .env.next
grep -qx 'APP_DEBUG=false' .env.next
# Prevent accidental replacement of the production application/encryption and database keys.
if [[ -f .env ]]; then
  for key in APP_KEY DATABASE_URL MYSQL_PASSWORD; do
    [[ "$(grep "^$key=" .env)" == "$(grep "^$key=" .env.next)" ]] || { echo "Refusing unplanned rotation of $key"; exit 1; }
  done
fi
export POS_IMAGE="loki-pos:$1"
# A deployment artifact must not be able to replace the database or any other image.
python3 - "$POS_IMAGE" <<'IMAGE_CHECK'
import json, sys, tarfile
with tarfile.open("loki-pos.tar.gz", "r:gz") as archive:
    member = archive.getmember("manifest.json")
    if not member.isfile() or member.size > 1000000:
        raise SystemExit("Invalid image manifest")
    manifest = json.load(archive.extractfile(member))
    if len(manifest) != 1 or manifest[0].get("RepoTags") != [sys.argv[1]]:
        raise SystemExit("Unexpected image tags")
    try:
        repositories = archive.getmember("repositories")
    except KeyError:
        repositories = None
    if repositories is not None:
        if not repositories.isfile() or repositories.size > 1000000:
            raise SystemExit("Invalid repositories manifest")
        names = json.load(archive.extractfile(repositories))
        repo, tag = sys.argv[1].split(":")
        if set(names) != {repo} or set(names[repo]) != {tag}:
            raise SystemExit("Unexpected repository tags")
IMAGE_CHECK
docker load -i loki-pos.tar.gz
docker image inspect "$POS_IMAGE" >/dev/null
mv .env.next .env
compose=(docker compose --project-name loki-pos --env-file /opt/loki-pos/.env -f /opt/loki-pos/compose.production.yml)
"${compose[@]}" config --quiet
"${compose[@]}" up -d --wait --wait-timeout 600 db clamav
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
# Test the actual configured host while connecting directly to the private app socket.
public_host="$(python3 - <<'HOST_CHECK'
from pathlib import Path
from urllib.parse import urlsplit
import re
url = next(line.split("=", 1)[1] for line in Path(".env").read_text().splitlines() if line.startswith("APP_URL="))
parsed = urlsplit(url)
if parsed.scheme not in ("http", "https") or not re.fullmatch(r"[A-Za-z0-9.-]+(?::[0-9]{1,5})?", parsed.netloc):
    raise SystemExit("Invalid APP_URL host for deployment smoke test")
print(parsed.netloc)
HOST_CHECK
)"
curl --fail --silent --show-error -H "Host: $public_host" http://127.0.0.1:6000/up >/dev/null
curl --fail --silent --show-error -H "Host: $public_host" http://127.0.0.1:6000/api/version >/dev/null
printf '%s\n' "$1" > .deployed-revision
rm -f loki-pos.tar.gz
echo "Healthy release $1 on port 6000"

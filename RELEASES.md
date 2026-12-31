# Loki POS release process

- Normal changes enter `master` through pull requests. Squash merge only after CI passes.
- Create a new release branch from current `prod`, never from `master`:
  ```sh
  git fetch origin
  git switch -c release/2027-01-01 origin/prod
  git cherry-pick -x <master-squash-commit>
  git push -u origin HEAD
  gh pr create --base prod --head release/2027-01-01
  ```
- Repeat the cherry-pick for each approved master PR, in dependency order. Conflicts or extra changes fail the exact-patch release guard; resolve the changes through a new master PR rather than altering the release.
- Production CI verifies the release itself, and only a successful push to protected `prod` can deploy. The image is built by CI, not rebuilt on the VPS.
- Forward-only migration checks intentionally reject modified, renamed, deleted, or obviously destructive migrations; they are not a proof that arbitrary Go code cannot damage data. Both fresh and upgrade migration runs must pass with disposable MySQL. A backup is taken before each deployment. A failed migration stops deployment; do not use migrate:fresh or automatically roll back production schema.
- Production storage and MySQL are persistent Docker volumes. Port 6000 is loopback-only until an HTTPS domain is selected. SSH tunnel: `ssh -L 6000:127.0.0.1:6000 dotops@104.218.48.124`.
- The GitHub `vps-production` environment holds the dedicated SSH key, pinned host key and production .env. Never commit these. The database root password stays on the VPS. The SSH deployment identity has no Docker group or general sudo rights. It may upload only .env and image artifacts, and invoke the root-owned restricted deploy entrypoint. Changes to the root-owned Compose topology or deployment script must be reviewed and installed separately by an administrator. Seed the plans and inventory baselines once, never the development test-user seeder.
- Product images use the private `clamav:3310` service in `compose.production.yml`. Its signature database persists in the `clamav` volume; port 3310 is not published. All app processes wait for a healthy scanner, and deployments allow up to ten minutes for initial signature downloads before stopping the running application.
- To install this scanner change, an administrator must install the reviewed `compose.production.yml` at `/opt/loki-pos/compose.production.yml` and `scripts/deploy-production.sh` at `/usr/local/sbin/lokipos-release`, preserving root ownership and existing permissions. The restricted deployment identity cannot install these files. Allow at least 3 GiB RAM for ClamAV in addition to the application and database (4 GiB preferred for ClamAV).
- After installation and deployment, verify ClamAV, app, worker and scheduler are healthy. Test a new image upload through scanning and thumbnail generation, then retry the failed media jobs in the admin UI. Uploads expire after 24 hours; expired or purged uploads must be uploaded again.
- No email provider has been configured; email requires separate production configuration.

**English** | [Українська](README.uk.md) | [Русский](README.ru.md)

# telepush-rebuild

[![image](https://github.com/extoor/telepush-rebuild/actions/workflows/image.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/image.yml)
[![image scan](https://github.com/extoor/telepush-rebuild/actions/workflows/scan.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/scan.yml)
[![checks](https://github.com/extoor/telepush-rebuild/actions/workflows/checks.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/checks.yml)
[![upstream](https://github.com/extoor/telepush-rebuild/actions/workflows/upstream.yml/badge.svg)](https://github.com/extoor/telepush-rebuild/actions/workflows/upstream.yml)
[![license](https://img.shields.io/github/license/extoor/telepush-rebuild)](LICENSE)

[Telepush](https://github.com/muety/telepush) (a Telegram bot that forwards webhooks and messages to chats), built
from the upstream release without known HIGH / CRITICAL vulnerabilities, without a shell, as a non-root user, and
without secrets in the command line or the log.

Image: `ghcr.io/extoor/telepush-rebuild`, linux/amd64 and linux/arm64.

## Why

The upstream image 4.2.2 has 53 HIGH / CRITICAL findings (trivy): an old Alpine and a binary built with Go 1.26.0.
Its entrypoint script also passes the bot token and the URL secret as command-line flags (visible to `ps` on the
host), and telepush logs the URL secret, the push tokens it issues and, on network errors, the API URL with the bot
token.

## What differs from upstream

| | upstream | this image |
|---|---|---|
| Build | `golang:alpine`, `alpine` (unpinned) | current Go and `distroless/static-debian13:nonroot`, both pinned by digest (Dependabot) |
| User | root | 65532:65532, read-only root file system works |
| Shell, package manager | yes | no |
| Settings | entrypoint script turns `APP_*` into flags | the same `APP_*` read inside the process (`rebuild/env.go`), nothing secret in argv |
| Log | URL secret, push tokens, token in error URLs | bot token and URL secret replaced with `***`, push tokens not logged |
| Health check | none | `HEALTHCHECK` with `telepush -healthcheck` (GET `/`) |
| Data | `VOLUME /srv/data` | `/srv/data` owned by 65532, no `VOLUME` |

The variables are those of upstream's [entrypoint](upstream/entrypoint.sh): `APP_TOKEN`, `APP_MODE` (default
`webhook`), `APP_METRICS`, `APP_URL_SECRET`, `APP_RATE_LIMIT`, `APP_CMD_RATE_LIMIT`, `APP_BLACKLIST`,
`APP_WHITELIST`, `APP_USE_HTTPS`, `APP_CERT_PATH`, `APP_KEY_PATH`, plus `APP_PORT` (default 8080). Flags given as the
container's command still work and win over the variables; do not pass `-token` that way (it would be in argv again).

## Tags

- `<version>-sec` (e.g. `4.2.2-sec`), `<version>-sec-r<n>` for a rebuild of the same upstream version with changes
  here (see [CHANGELOG.md](CHANGELOG.md)); pin it with its digest;
- `latest` and `sha-<commit>` from `main`; `weekly-<date>` from the weekly rebuild (current base images).

## Usage (docker compose)

```yaml
services:
  telepush:
    image: ghcr.io/extoor/telepush-rebuild:4.2.2-sec@sha256:<digest>
    environment:
      APP_TOKEN: ${TELEPUSH_TOKEN}          # from a git-ignored .env
      APP_URL_SECRET: ${TELEPUSH_URL_SECRET}
    volumes:
      - ./data:/srv/data                     # owned by 65532:65532
    read_only: true
    cap_drop: [ALL]
    security_opt: [no-new-privileges:true]
    mem_limit: 64m
    pids_limit: 64
```

Data written by the upstream image belongs to root: give it to 65532 once (`chown -R 65532:65532 ./data`).

## How it is built and checked

- `upstream.env` pins the release and its commit; `fetch-upstream.sh` clones it into `./src`, checks the commit and
  stops when upstream's Dockerfile or entrypoint changed (copies in `upstream/`).
- `test.yml` (every pull request and push): build, trivy (any HIGH / CRITICAL fails), not root and no shell, a
  read-only run with a throw-away token: `/` answers, healthy, the token and the URL secret are neither in the command
  line nor in the log.
- `image.yml`: on `main` publishes the image with provenance attestation and SBOM, creates the git tag of a new
  release; weekly rebuild; Dependabot pull requests are merged when green (major updates are left for a person).
- `scan.yml`: daily trivy scan of `latest` (Security tab, red badge on a new CVE); `upstream.yml`: daily check for a
  new telepush release (red badge, then the bump is done by hand).

New upstream release: read its notes, set `TELEPUSH_VERSION`, `TELEPUSH_COMMIT` and `REVISION=1` in `upstream.env`,
run `./fetch-upstream.sh`, add a CHANGELOG entry, push.

## License

MIT, as upstream ([LICENSE](LICENSE)).

# Changelog

One entry per image release tag (`<telepush-version>-sec[-r<n>]`, see upstream.env); the top one must match
upstream.env (checked by the checks workflow).

## 4.2.2-sec

2026-12-16

- First build: telepush 4.2.2 (muety/telepush, commit 8f83242) with Go 1.27.5 (Alpine 3.25, pinned by digest), static,
  on `gcr.io/distroless/static-debian13:nonroot` (pinned by digest), runs as 65532:65532. Upstream image 4.2.2:
  53 HIGH / CRITICAL by trivy (27 Alpine packages, 26 Go 1.26.0 standard library).
- No entrypoint script: the APP_* variables of upstream's entrypoint are read inside the process (package
  `aaa_rebuild`), so the bot token and the URL secret are not in the command line; both are filtered out of the log
  (upstream logs the webhook path with the URL secret; Go's HTTP errors quote the API URL with the token).
- The push token issued to a chat is no longer logged.
- `telepush -healthcheck` and a HEALTHCHECK in the image.

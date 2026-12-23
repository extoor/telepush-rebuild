# Telepush (github.com/muety/telepush) built from the upstream release in ./src (fetch-upstream.sh), so the image has no
# known HIGH / CRITICAL vulnerability. Differences from upstream (upstream/Dockerfile, upstream/entrypoint.sh):
#   - built with the current Go, pinned by digest (Dependabot proposes updates), static (CGO off), trimmed paths;
#   - runs on gcr.io/distroless/static-debian13:nonroot (CA certificates, time zones, no shell, no package manager) as
#     65532:65532, so the root file system can be read-only;
#   - no entrypoint script: the package rebuild/ (aaa_rebuild) reads the same APP_* variables inside the process, so
#     the bot token and the URL secret are not in the process's command line, filters both out of the log, and adds
#     `-healthcheck` (HEALTHCHECK);
#   - api/api.go no longer logs the push token it issues to a chat (whoever has it can send to that chat);
#   - /srv/data belongs to 65532, no VOLUME (mount one there, or a tmpfs to try it out).
# The build context is the repository root; the upstream sources are in ./src.

FROM docker.io/library/golang:1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS=-trimpath
COPY src/go.mod src/go.sum ./
RUN go mod download && go mod verify
COPY src/ ./
COPY rebuild/env.go ./aaa_rebuild/env.go
COPY rebuild/import.go ./zz_rebuild_import.go
# the issued push token stays out of the log; fails when upstream changes that line (port the change)
RUN sed -i 's/log.Printf("sending new token %s to %d", token, chatId)/log.Printf("sending new token to %d", chatId)/' \
        api/api.go \
    && grep -q 'log.Printf("sending new token to %d", chatId)' api/api.go \
    && ! grep -q 'sending new token %s' api/api.go
RUN gofmt -l aaa_rebuild zz_rebuild_import.go | (! grep .) \
    && go vet ./aaa_rebuild \
    && go build -ldflags '-s -w' -o /out/telepush . \
    && mkdir -p /out/data

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
WORKDIR /app
COPY --from=build /out/telepush /app/telepush
COPY --from=build /src/views /app/views
COPY --from=build /src/inlets.d /app/inlets.d
COPY --from=build --chown=65532:65532 /out/data /srv/data
ENV APP_MODE=webhook
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s CMD ["/app/telepush", "-healthcheck"]
ENTRYPOINT ["/app/telepush"]

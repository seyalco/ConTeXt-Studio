# Multi-stage OCI Containerfile for ConTeXt Studio (docs/foundation/003, 005, 009)
#
# Default target (`studio`): ships ONLY Apache-2.0 ConTeXt Studio code (zero GPL binaries).
# ConTeXt LMTX can be provisioned into the named volume on first run in one click
# from the web UI or via `docker compose exec studio context-studio setup --install-lmtx --yes`.
#
# Optional target (`studio-with-compiler`): aggregate convenience image that pre-installs
# standalone ConTeXt LMTX (GPLv3, separate external program) under /opt/context.

FROM node:26-bookworm-slim AS web-builder
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24-bookworm AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY web/assets.go ./web/assets.go
COPY --from=web-builder /src/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/context-studio ./cmd/context-studio

FROM debian:bookworm-slim AS studio
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl fontconfig fonts-dejavu-core util-linux \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --create-home --uid 10001 --shell /usr/sbin/nologin studio \
    && mkdir -p /data/projects /data/lmtx \
    && chown -R studio:studio /data

COPY --from=go-builder /out/context-studio /usr/local/bin/context-studio
COPY LICENSE THIRD_PARTY_NOTICES.md /usr/local/share/doc/context-studio/

USER studio
WORKDIR /data
ENV CONTEXT_STUDIO_BIND=0.0.0.0 \
    CONTEXT_STUDIO_PORT=3321 \
    CONTEXT_STUDIO_PROJECTS=/data/projects \
    CONTEXT_STUDIO_CONTEXT_ROOT=/data/lmtx \
    CONTEXT_STUDIO_RUNNER=direct

EXPOSE 3321
VOLUME ["/data/projects", "/data/lmtx"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD curl -fsS http://127.0.0.1:3321/api/health >/dev/null || exit 1

ENTRYPOINT ["context-studio"]
CMD ["serve"]

# Optional aggregate target with pre-installed standalone ConTeXt LMTX (GPLv3).
# ConTeXt Studio remains Apache-2.0; ConTeXt LMTX is an independent external program.
FROM studio AS studio-with-compiler
USER root
RUN mkdir -p /opt/context && chown studio:studio /opt/context
USER studio
ENV CONTEXT_STUDIO_CONTEXT_ROOT=/opt/context
RUN context-studio setup --projects-dir /tmp/seed --lmtx-dir /opt/context --install-lmtx --yes \
    && rm -rf /tmp/seed

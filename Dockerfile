# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM node:24-bookworm-slim AS frontend
WORKDIR /src
COPY web/package*.json web/
RUN npm --prefix web ci
COPY web/ web/
RUN npm --prefix web run build

FROM --platform=$BUILDPLATFORM golang:1.26.11-bookworm AS builder
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go router.go devices.go interfaces.go access.go policy_audit.go protections.go sync.go wifi.go tls_identity.go schedules.go onboarding.go rest_discovery.go ./
COPY internal/accesscontrol internal/accesscontrol
COPY internal/ui/ui.go internal/ui/
COPY --from=frontend /src/internal/ui/dist/ internal/ui/dist/
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /jekitik .

RUN mkdir -p /volume/data && touch /volume/data/.keep

FROM scratch
LABEL org.opencontainers.image.title="Jekitik" org.opencontainers.image.version="V1.0 Beta1" org.opencontainers.image.licenses="GPL-3.0-only"
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /jekitik /jekitik
COPY LICENSE THIRD-PARTY-NOTICES.txt /licenses/
ENV JEKITIK_DATA=/data JEKITIK_LISTEN=0.0.0.0:8443 TZ=America/Sao_Paulo
COPY --from=builder --chown=65532:65532 /volume/ /
VOLUME ["/data"]
EXPOSE 8443
USER 65532:65532
ENTRYPOINT ["/jekitik"]

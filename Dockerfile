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
# All root Go sources are copied; go build ignores *_test.go.
COPY *.go ./
COPY internal/accesscontrol internal/accesscontrol
COPY internal/ui/ui.go internal/ui/
COPY --from=frontend /src/internal/ui/dist/ internal/ui/dist/
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /jekitik .

RUN apt-get update && apt-get install -y --no-install-recommends libcap2-bin && rm -rf /var/lib/apt/lists/* \
 && setcap cap_net_bind_service=p /jekitik && getcap /jekitik
RUN mkdir -p /volume/data && touch /volume/data/.keep

FROM scratch
LABEL org.opencontainers.image.title="Jekitik" org.opencontainers.image.version="V1.0 Beta1" org.opencontainers.image.licenses="GPL-3.0-only"
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /jekitik /jekitik
COPY LICENSE THIRD-PARTY-NOTICES.txt /licenses/
ENV JEKITIK_DATA=/data JEKITIK_LISTEN=0.0.0.0:8443 TZ=America/Sao_Paulo
COPY --from=builder --chown=65532:65532 /volume/ /
VOLUME ["/data"]
EXPOSE 8443 53/tcp 53/udp 80/tcp
USER 65532:65532
ENTRYPOINT ["/jekitik"]

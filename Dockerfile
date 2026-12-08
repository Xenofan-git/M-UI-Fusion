# syntax=docker/dockerfile:1.7

FROM --platform=$BUILDPLATFORM golang:1.26-bookworm AS m-ui-build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG MUI_VERSION=dev
ARG TARGETARCH

RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH \
    go build \
      -buildvcs=false \
      -trimpath \
      -ldflags="-s -w -X main.version=${MUI_VERSION}" \
      -o /out/m-ui \
      .


FROM --platform=$BUILDPLATFORM debian:bookworm-slim AS mihomo-download

ARG MIHOMO_VERSION=1.19.34
ARG TARGETARCH
ARG MIHOMO_SHA256_AMD64=2763f5b414527f7baf6dc57e3f82f3ab561eedf34bfd7c2f2cde1f7e592efe06
ARG MIHOMO_SHA256_ARM64=daaf78a6240a282cdfd75bcbf98fe321f6bd52765cc29e79f344191198f0b50f

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl gzip \
    && rm -rf /var/lib/apt/lists/*

RUN set -eux; \
    case "$TARGETARCH" in amd64) arch=amd64-compatible; hash="$MIHOMO_SHA256_AMD64";; arm64) arch=arm64; hash="$MIHOMO_SHA256_ARM64";; *) exit 1;; esac; \
    archive="mihomo-linux-$arch-v${MIHOMO_VERSION}.gz"; \
    curl --fail --location --retry 3 \
      "https://github.com/MetaCubeX/mihomo/releases/download/v${MIHOMO_VERSION}/${archive}" \
      --output "/tmp/${archive}"; \
    echo "$hash  /tmp/${archive}" | sha256sum --check --strict; \
    gzip --decompress "/tmp/${archive}"; \
    mv "/tmp/${archive%.gz}" /tmp/mihomo; \
    chmod 0755 /tmp/mihomo


FROM debian:bookworm-slim

ARG MUI_VERSION=dev

LABEL org.opencontainers.image.title="M-UI Fusion" \
      org.opencontainers.image.description="Mihomo management panel with subscriptions, balancers, routing, and Sniffer" \
      org.opencontainers.image.source="https://github.com/Xenofan-git/M-UI-Fusion" \
      org.opencontainers.image.licenses="GPL-3.0-only" \
      org.opencontainers.image.version="${MUI_VERSION}" \
      io.m-ui-fusion.lifecycle="v1"

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /opt/m-ui

RUN mkdir -p /opt/m-ui/bin /opt/m-ui/bootstrap /opt/m-ui/core /opt/m-ui/data

COPY --from=m-ui-build /out/m-ui /opt/m-ui/bin/m-ui
COPY --from=mihomo-download /tmp/mihomo /opt/m-ui/bootstrap/mihomo
COPY docker/entrypoint.sh /usr/local/bin/m-ui-entrypoint

RUN chmod 0755 \
      /opt/m-ui/bin/m-ui \
      /opt/m-ui/bootstrap/mihomo \
      /usr/local/bin/m-ui-entrypoint

ENV TZ=UTC \
    MUI_RUNTIME=docker \
    MUI_DATA_DIR=/opt/m-ui/data \
    MUI_CORE_PATH=/opt/m-ui/core/mihomo

VOLUME ["/opt/m-ui/data", "/opt/m-ui/core"]

EXPOSE 2053/tcp 12080/tcp 12080/udp 2096/tcp

STOPSIGNAL SIGTERM

ENTRYPOINT ["/usr/local/bin/m-ui-entrypoint"]

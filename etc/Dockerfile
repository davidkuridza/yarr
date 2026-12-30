ARG MISE_VERSION=2026.12.14-debian@sha256:a323a0b3e5dd11d9ac5c7002277136b5f84eed26718e726b51be2c3409cac8e7
ARG ALPINE_VERSION=3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

FROM --platform=$BUILDPLATFORM docker.io/jdxcode/mise:$MISE_VERSION AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc=4:14.2.0-1 \
    libc6-dev=2.41-12+deb13u6 \
    && rm -rf /var/lib/apt/lists/*

ENV MISE_TRUSTED_CONFIG_PATHS=/src MISE_TASK_RUN_AUTO_INSTALL=false

WORKDIR /src

COPY mise.toml .
RUN mise install go node zig
COPY . .

ARG TARGETARCH
ARG TARGETVARIANT

RUN --mount=type=cache,target=/root/.npm \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/root/.cache/zig \
    mise run build:linux_$TARGETARCH$TARGETVARIANT && cp out/linux_$TARGETARCH$TARGETVARIANT/yarr /yarr

FROM docker.io/library/alpine:$ALPINE_VERSION

RUN apk add --no-cache ca-certificates=20261020-r0 && update-ca-certificates

# a new volume copies this owner, so the non-root user can write to it
RUN mkdir /data && chown 1000:1000 /data

COPY --from=builder /yarr /usr/local/bin/yarr

ENV YARR_ADDR=0.0.0.0:7070 YARR_DB=/data/yarr.db
EXPOSE 7070
USER 1000:1000
ENTRYPOINT ["/usr/local/bin/yarr"]

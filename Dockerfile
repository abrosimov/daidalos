# The linux/amd64 image: the pinned tools, each verified against its sha256 by
# cmd/supply before it enters the image, nothing fetched at run time, and the
# entrypoint cmd/daidalos with the pins and registry files it reads and the
# template model directory its template command copies.
# `task image:build` builds it; `--build-context pins=<dir>` builds it from the
# pins.txtpb in <dir> instead of toolchain/pins.txtpb.
# ariadne-kadmou[image-recipe|implements|kadmos://oikos/requirements/2026/10/REQ-00027-runs-without-network.md]

ARG GO_IMAGE=golang:1.27.4-trixie@sha256:f18c3d73a184fb0582828510722e723b63a93f7188d11dd223d9be6f6880e65d
# Ubuntu 24.04 is what tlapm's release is built on, and it ships the bash that
# apalache-mc needs and the ps that tlapm runs at start-up.
ARG BASE_IMAGE=ubuntu:24.04@sha256:73b999393d07f2bf65a40373778a44dc9a6d54ad7718d29247d8ff9413c4d6a8

FROM scratch AS pins
COPY toolchain/pins.txtpb /pins.txtpb

FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS go
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-trimpath
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY buf.yaml buf.gen.yaml ./
COPY proto proto
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go tool buf generate

# Only the packages supply is built from, so that a change to the entrypoint
# alone does not download and verify every artefact again.
FROM go AS supply
COPY cmd/supply cmd/supply
COPY internal/layout internal/layout
COPY internal/pins internal/pins
COPY internal/registry internal/registry
COPY internal/supply internal/supply
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -o /out/build/supply ./cmd/supply \
 && GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o /out/target/supply ./cmd/supply

# Runs on the build platform: downloading and verifying need no emulation.
FROM supply AS install
ARG TARGETPLATFORM
COPY toolchain/registry.txtpb toolchain/apalache-empty-config.json /toolchain/
RUN --mount=type=bind,from=pins,target=/pins \
    /out/build/supply install --pins /pins/pins.txtpb --platform "$TARGETPLATFORM" --dest /opt/daidalos \
 && /out/build/supply observe-isabelle --pins /pins/pins.txtpb --dest /opt/daidalos \
 && /out/build/supply library-path --registry /toolchain/registry.txtpb --dest /opt/daidalos \
 && cp /pins/pins.txtpb /toolchain/registry.txtpb /toolchain/apalache-empty-config.json /opt/daidalos/

FROM go AS entrypoint
COPY cmd cmd
COPY internal internal
ARG TARGETOS TARGETARCH
# The version the tools report names: a development version until a published
# tag, the first of which is 0.1.0 (D-045); `task image:build VERSION=<v>` sets it.
ARG IMAGE_VERSION=0.1.0-dev
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags "-X main.imageVersion=${IMAGE_VERSION}" -o /out/daidalos ./cmd/daidalos

FROM ${BASE_IMAGE} AS image
COPY --from=install /opt/daidalos /opt/daidalos
ENV JAVA_HOME=/opt/daidalos/jdk/home
ENV PATH=/opt/daidalos/jdk/home/bin:/opt/daidalos/apalache/home/bin:/opt/daidalos/tlapm/home/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
RUN --mount=type=bind,from=supply,source=/out/target/supply,target=/usr/local/bin/supply \
    supply check-tlapm
COPY template /opt/daidalos/template
COPY --from=entrypoint /out/daidalos /usr/local/bin/daidalos
ENTRYPOINT ["/usr/local/bin/daidalos"]

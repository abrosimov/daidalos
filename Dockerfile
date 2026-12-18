# The image for one platform, linux/amd64 or linux/arm64: the pinned tools,
# each verified against its sha256 by cmd/supply before it enters the image,
# their licence texts, nothing fetched at run time, and the entrypoint
# cmd/daidalos with the pins and registry files it reads and the template model
# directory its template command copies.
# `task image:build` builds it with the arguments `supply build-args` derives
# from the pins: the base image, the version and the labels, so that this file
# names no version. `--build-context pins=<dir>` builds it from the pins.env
# in <dir> instead of the repository's pins.env. `--build-context notices=<dir>`
# adds the third-party notices the release writes (cmd/quintnotices) to the
# licence directory, at their paths under <dir>; without it there are none.
# ariadne-kadmou[image-recipe|implements|kadmos://oikos/requirements/2026/10/REQ-00027-runs-without-network.md]

ARG GO_IMAGE=golang:1.27.4-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28
# The base image by the digest of the platform's manifest, from the pins file.
ARG BASE_IMAGE

FROM scratch AS pins
COPY pins.env /pins.env

FROM scratch AS notices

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
COPY internal/smokeresults internal/smokeresults
COPY internal/supply internal/supply
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -o /out/build/supply ./cmd/supply \
 && GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o /out/target/supply ./cmd/supply

# Runs on the build platform: downloading and verifying need no emulation.
FROM supply AS install
ARG TARGETPLATFORM
COPY toolchain/registry.txtpb toolchain/apalache-empty-config.json /toolchain/
COPY toolchain/licences /toolchain/licences
RUN --mount=type=bind,from=pins,target=/pins --mount=type=bind,from=notices,target=/notices \
    /out/build/supply install --pins /pins/pins.env --platform "$TARGETPLATFORM" --dest /opt/daidalos \
 && /out/build/supply observe-isabelle --pins /pins/pins.env --dest /opt/daidalos \
 && /out/build/supply library-path --registry /toolchain/registry.txtpb --dest /opt/daidalos \
 && /out/build/supply licences --pins /pins/pins.env --dest /opt/daidalos --repository /toolchain/licences \
 && cp -R /notices/. /opt/daidalos/licenses/ \
 && cp /pins/pins.env /toolchain/registry.txtpb /toolchain/apalache-empty-config.json /opt/daidalos/

FROM go AS entrypoint
COPY cmd cmd
COPY internal internal
ARG TARGETOS TARGETARCH
# The version the tools report names, the same as the image's version label:
# a development version until a published tag, the first of which is 0.1.0
# (D-045); `task image:build VERSION=<v>` sets it.
ARG IMAGE_VERSION
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags "-X main.imageVersion=${IMAGE_VERSION}" -o /out/daidalos ./cmd/daidalos

FROM ${BASE_IMAGE} AS image
COPY --from=install /opt/daidalos /opt/daidalos
ENV JAVA_HOME=/opt/daidalos/jdk/home
ENV PATH=/opt/daidalos/jdk/home/bin:/opt/daidalos/apalache/home/bin:/opt/daidalos/tlapm/home/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
RUN --mount=type=bind,from=supply,source=/out/target/supply,target=/usr/local/bin/supply \
    supply check-tlapm
COPY template /opt/daidalos/template
COPY LICENSE NOTICE /opt/daidalos/licenses/daidalos/
COPY --from=entrypoint /out/daidalos /usr/local/bin/daidalos
ENTRYPOINT ["/usr/local/bin/daidalos"]

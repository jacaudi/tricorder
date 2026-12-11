# syntax=docker/dockerfile:1.29@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183
# check=error=true

# The tricorder image: runs the MCP skills server (stdio by default, HTTP with
# TRICORDER_MCP_ADDR). Context is the repository root.
#
# go.mod's toolchain line is go1.27.4 and the build runs with GOTOOLCHAIN=local,
# so the builder's own Go builds it rather than downloading a toolchain.
# Each image is pinned to its manifest-list digest, keeping the tag (go-standards
# §9.5); Renovate moves golang:1.27's digest to each new 1.27 patch without a
# release-age wait, since, like distroless's, it carries no release timestamp.
ARG VERSION=
ARG COMMIT=
ARG DATE=

# The builder always runs on the build host's platform and cross-compiles
# (CGO_ENABLED=0), so a multi-arch build never emulates the Go toolchain.
FROM --platform=$BUILDPLATFORM golang:1.27@sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb AS builder
ARG VERSION
ARG COMMIT
ARG DATE
ARG TARGETOS
ARG TARGETARCH
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
# An empty VERSION, COMMIT or DATE passes no -X, so main.go's default ("dev" or "unknown") stands.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath \
      -ldflags "-s -w ${VERSION:+-X main.version=${VERSION}} ${COMMIT:+-X main.commit=${COMMIT}} ${DATE:+-X main.date=${DATE}}" \
      -o /tricorder ./cmd/tricorder

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=builder /tricorder /tricorder
COPY LICENSE /

EXPOSE 8080

ENTRYPOINT ["/tricorder"]
CMD ["mcp"]

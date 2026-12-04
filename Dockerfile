# syntax=docker/dockerfile:1.29
# check=error=true

# The tricorder image: runs the MCP skills server (stdio by default, HTTP with
# TRICORDER_MCP_ADDR). Context is the repository root.
#
# go.mod's toolchain line is go1.27.4 and the build runs with GOTOOLCHAIN=local,
# so the builder's own Go builds it rather than downloading a toolchain.
# golang:1.27 tracks the latest 1.27 patch.
ARG VERSION=
ARG COMMIT=
ARG DATE=

# The builder always runs on the build host's platform and cross-compiles
# (CGO_ENABLED=0), so a multi-arch build never emulates the Go toolchain.
FROM --platform=$BUILDPLATFORM golang:1.27 AS builder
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

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=builder /tricorder /tricorder
COPY LICENSE /

EXPOSE 8080

ENTRYPOINT ["/tricorder"]
CMD ["mcp"]

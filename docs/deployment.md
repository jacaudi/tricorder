# Deployment

This page is a task guide: run `tricorder mcp`, the Agent Skills server, as a binary, as a
container, or on Kubernetes. [MCP Server](mcp-server.md) is the reference for its settings and
what it serves.

The pins below name the current release, but `cmd/tricorder`, the container image
`ghcr.io/jacaudi/tricorder` and the Helm chart `oci://ghcr.io/jacaudi/charts/tricorder` are
published from the first release after 0.7.0 (0.8.0). Until then, build from a clone of this
repository: `go build -o bin/tricorder ./cmd/tricorder` instead of `go install …@v…`,
`go run ./cmd/tricorder` instead of `go run …/cmd/tricorder@v…`,
`docker build -t localhost/tricorder:dev .` for the image, and `chart/` for the chart. The commands use `docker`; `podman` takes the same arguments.

The HTTP listener is plaintext and has no authentication: terminate TLS and authenticate in front
of it.

## Binary Over Stdio

Install the binary and let the MCP client start it:

<!-- x-release-please-start-version -->
```bash
go install github.com/jacaudi/tricorder/cmd/tricorder@v0.7.0
```
<!-- x-release-please-end -->

[`examples/mcp.json`](examples/mcp.json) is the client entry; Claude Code takes the same with
`claude mcp add tricorder -- tricorder mcp`. Settings can also come from a config file in the
working directory: [`examples/config.yaml`](examples/config.yaml).

## Container Over Stdio

The client starts the container and speaks MCP over its stdin and stdout; `-i` keeps stdin open:

<!-- x-release-please-start-version -->
```bash
docker run -i --rm ghcr.io/jacaudi/tricorder:v0.7.0 mcp
```
<!-- x-release-please-end -->

## Container Over HTTP

Inside the container the server must listen on `0.0.0.0`; publish the port on the host's loopback
only:

```bash
docker run -d --rm -e TRICORDER_MCP_ADDR=0.0.0.0:8080 -p 127.0.0.1:8080:8080 \
  ghcr.io/jacaudi/tricorder:v0.7.0 mcp # x-release-please-version
```

The endpoint is `http://127.0.0.1:8080/mcp`, with `/healthz` and `/readyz` beside it.

## Kubernetes With Helm

[`examples/helm-values.yaml`](examples/helm-values.yaml) sets the image, the drain and the
resources, with an ingress and an HTTPRoute to uncomment; `chart/values.yaml` lists every key.
Copy the file from this repository, then:

<!-- x-release-please-start-version -->
```bash
helm install tricorder oci://ghcr.io/jacaudi/charts/tricorder --version 0.7.0 -n tricorder --create-namespace -f helm-values.yaml
```
<!-- x-release-please-end -->

Without an ingress or a route, reach it from your machine at `http://127.0.0.1:8080/mcp`:

```bash
kubectl port-forward svc/tricorder 8080:8080 -n tricorder
```

## Kubernetes With Flux

Flux must be installed in the cluster. [`examples/flux.yaml`](examples/flux.yaml) is an
`OCIRepository` for the chart and a `HelmRelease` with the same values as `helm-values.yaml`.
Copy it from this repository, then apply it, or commit it where Flux reconciles:

```bash
kubectl create namespace tricorder
kubectl apply -n tricorder -f flux.yaml
```

[← Back to README](../README.md)

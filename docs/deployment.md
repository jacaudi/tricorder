# Deployment

This page is a task guide: run `tricorder mcp`, the Agent Skills server, as a binary, as a
container, or on Kubernetes. [MCP Server](mcp-server.md) is the reference for its settings and
what it serves.

The container image `ghcr.io/jacaudi/tricorder` and the Helm chart
`oci://ghcr.io/jacaudi/charts/tricorder` are published from the first release after 0.7.0
(0.8.0); until then, build the image with `podman build -t localhost/tricorder:dev .` and install the
chart from `chart/`.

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

<!-- x-release-please-start-version -->
```bash
docker run -d --rm -e TRICORDER_MCP_ADDR=0.0.0.0:8080 -p 127.0.0.1:8080:8080 ghcr.io/jacaudi/tricorder:v0.7.0 mcp
```
<!-- x-release-please-end -->

The endpoint is `http://127.0.0.1:8080/mcp`, with `/healthz` and `/readyz` beside it.

## Kubernetes With Helm

[`examples/helm-values.yaml`](examples/helm-values.yaml) sets two replicas, the drain, the
resources and an ingress with TLS; `chart/values.yaml` lists every key:

<!-- x-release-please-start-version -->
```bash
helm install tricorder oci://ghcr.io/jacaudi/charts/tricorder --version 0.7.0 -f docs/examples/helm-values.yaml
```
<!-- x-release-please-end -->

## Kubernetes With Flux

[`examples/flux.yaml`](examples/flux.yaml) is an `OCIRepository` for the chart and a `HelmRelease`
with the same values as `helm-values.yaml`. Apply it, or commit it where Flux reconciles:

```bash
kubectl apply -n tricorder -f docs/examples/flux.yaml
```

[← Back to README](../README.md)

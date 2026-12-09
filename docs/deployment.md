# Deployment

This page is a task guide: run `tricorder mcp`, the Agent Skills server, as a binary, as a
container, or on Kubernetes. [MCP Server](mcp-server.md) is the reference for its settings and
what it serves.

The pins below name the current release. The commands use `docker`; `podman` takes the same
arguments.

The HTTP listener is plaintext and has no authentication: terminate TLS and authenticate in front
of it.

## Binary Over Stdio

Install the binary and let the MCP client start it:

<!-- x-release-please-start-version -->
```bash
go install github.com/jacaudi/tricorder/cmd/tricorder@v1.0.0
```
<!-- x-release-please-end -->

[`examples/mcp.json`](examples/mcp.json) is the client entry; Claude Code takes the same with
`claude mcp add tricorder -- tricorder mcp`. Settings can also come from a config file in the
working directory: [`examples/config.yaml`](examples/config.yaml).

## Container Over Stdio

The client starts the container and speaks MCP over its stdin and stdout; `-i` keeps stdin open:

<!-- x-release-please-start-version -->
```bash
docker run -i --rm ghcr.io/jacaudi/tricorder:v1.0.0 mcp
```
<!-- x-release-please-end -->

## Container Over HTTP

Inside the container the server must listen on `0.0.0.0`; publish the port on the host's loopback
only:

```bash
docker run -d --rm -e TRICORDER_MCP_ADDR=0.0.0.0:8080 -p 127.0.0.1:8080:8080 \
  ghcr.io/jacaudi/tricorder:v1.0.0 mcp # x-release-please-version
```

The endpoint is `http://127.0.0.1:8080/mcp`, with `/healthz` and `/readyz` beside it.

## Verify the Image

CI signs every image it pushes with keyless cosign and attaches its SLSA build provenance as an
attestation, both on the image index digest, and attaches an SBOM to each platform's manifest
digest; images up to v0.8.3 predate this. `docker buildx imagetools inspect
ghcr.io/jacaudi/tricorder:<tag>` prints the index digest and each platform's.

These commands prove that main's run of `ci-build.yml` built and signed the image; a pull request's
image fails them. The certificate and the provenance name that run's commit, which for a
`release-republish` rebuild is main's head rather than the tag's, so the release variant below
fails for such a rebuild by design unless main's head is still the tagged commit; the plain
commands apply to it. The variant fails the same way, and the plain commands apply, when the tagged
commit's own run never reached `release` (cancelled by a newer push, or failed) and a later run of
main cut the tag, since that run's `release-image` names its own commit. A `release-republish`
retag copies the CI-built image index unchanged, so its digest keeps its signature and
attestations. The `cosign verify` command needs cosign 2.6.3 or newer (v3 included); older
releases find no signature (on 2.6.0–2.6.2, `--new-bundle-format` works around it):

```bash
gh attestation verify oci://ghcr.io/jacaudi/tricorder@sha256:<index digest> --repo jacaudi/tricorder \
  --signer-workflow jacaudi/tricorder/.github/workflows/ci-build.yml --source-ref refs/heads/main
gh attestation verify oci://ghcr.io/jacaudi/tricorder@sha256:<platform digest> --repo jacaudi/tricorder \
  --signer-workflow jacaudi/tricorder/.github/workflows/ci-build.yml --source-ref refs/heads/main \
  --predicate-type https://spdx.dev/Document/v2.3
cosign verify ghcr.io/jacaudi/tricorder@sha256:<index digest> \
  --certificate-identity-regexp '^https://github\.com/jacaudi/tricorder/\.github/workflows/ci-build\.yml@refs/heads/main$' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

The release variant also pins the commit the release tag names, so an image signed by main's run of
any other commit fails. Its first line sets `commit` in a clone of this repository; elsewhere, set
it with `commit=$(gh api repos/jacaudi/tricorder/commits/<tag> --jq .sha)`. An empty `commit`
stops each command instead of dropping the pin. The cosign flag reads Fulcio OID
1.3.6.1.4.1.57264.1.3, which Fulcio marks deprecated, and cosign has no flag for its replacement,
1.3.6.1.4.1.57264.1.13; the gh lines read the source repository digest, so they are unaffected:

<!-- x-release-please-start-version -->
```bash
commit=$(git rev-parse --verify 'v1.0.0^{commit}')
gh attestation verify oci://ghcr.io/jacaudi/tricorder@sha256:<index digest> --repo jacaudi/tricorder \
  --signer-workflow jacaudi/tricorder/.github/workflows/ci-build.yml --source-ref refs/heads/main \
  --source-digest "${commit:?}"
gh attestation verify oci://ghcr.io/jacaudi/tricorder@sha256:<platform digest> --repo jacaudi/tricorder \
  --signer-workflow jacaudi/tricorder/.github/workflows/ci-build.yml --source-ref refs/heads/main \
  --source-digest "${commit:?}" --predicate-type https://spdx.dev/Document/v2.3
cosign verify ghcr.io/jacaudi/tricorder@sha256:<index digest> \
  --certificate-identity-regexp '^https://github\.com/jacaudi/tricorder/\.github/workflows/ci-build\.yml@refs/heads/main$' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-github-workflow-sha "${commit:?}"
```
<!-- x-release-please-end -->

## Kubernetes With Helm

[`examples/helm-values.yaml`](examples/helm-values.yaml) sets the image, the drain and the
resources, with an ingress and an HTTPRoute to uncomment; `chart/values.yaml` lists every key.
Copy the file from this repository, then:

<!-- x-release-please-start-version -->
```bash
helm install tricorder oci://ghcr.io/jacaudi/charts/tricorder --version 1.0.0 -n tricorder --create-namespace -f helm-values.yaml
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

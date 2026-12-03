# Changelog

## [0.8.0](https://github.com/jacaudi/tricorder/compare/v0.7.0...v0.8.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* **cmd:** cmd/tricorder-mcp and cmd/tricorder-module are removed; run `tricorder mcp` and `tricorder module` (go run github.com/jacaudi/tricorder/cmd/tricorder@vX module). The MCP serverInfo.name is now "tricorder" (was "tricorder-mcp"). An invalid TRICORDER_MCP_ADDR now exits 2 (usage error) instead of 1.

### Features

* add the tricorder-lint and go-standards skills, with an embed package ([e25926d](https://github.com/jacaudi/tricorder/commit/e25926d519192aee74e5e7b787a37c0ccb0825c9))
* **chart:** add an OCI Helm chart for the MCP server on bjw-s common ([#43](https://github.com/jacaudi/tricorder/issues/43)) ([9014b40](https://github.com/jacaudi/tricorder/commit/9014b401dc70e8c71f61241e856ddde8a9f5407b))
* **cmd:** replace tricorder-mcp and tricorder-module with tricorder mcp and tricorder module ([#37](https://github.com/jacaudi/tricorder/issues/37)) ([7ea739c](https://github.com/jacaudi/tricorder/commit/7ea739c0ad8864d5331b5f839a2cb6aab35d0cd0))
* **lint:** add the phase 7 module rules, repo checks and rule fixes ([#25](https://github.com/jacaudi/tricorder/issues/25)) ([22bad06](https://github.com/jacaudi/tricorder/commit/22bad068a6f999a61980640e56a8fdf73b4fd0b1))
* **lint:** adopt the 2026-11 review items: txrollback, standards text and config ([#28](https://github.com/jacaudi/tricorder/issues/28)) ([a03a82e](https://github.com/jacaudi/tricorder/commit/a03a82eab5d6d477da0125f849fb769b1f1c3d18))
* **mcp:** add /healthz and /readyz and drain before shutdown over HTTP ([#39](https://github.com/jacaudi/tricorder/issues/39)) ([4d9935e](https://github.com/jacaudi/tricorder/commit/4d9935ef9c53879ac061010c4f9209ca46862038))
* **mcp:** serve the skills over mcp from tricorder-mcp ([3310de8](https://github.com/jacaudi/tricorder/commit/3310de889cb74eb14e8fb94ec2f4d56aa6246be7))
* serve the skills over MCP from cmd/tricorder-mcp ([8fdb16f](https://github.com/jacaudi/tricorder/commit/8fdb16f55f76c6984b05f8c30e50b6925a71359d))
* ship the skills as a Claude Code plugin ([abdf2b6](https://github.com/jacaudi/tricorder/commit/abdf2b6b2db7cd2612991cebb738a846b8ae6dc8))
* **skills:** version, license and supersede the MCP skills ([#20](https://github.com/jacaudi/tricorder/issues/20)) ([fc4cff4](https://github.com/jacaudi/tricorder/commit/fc4cff453e4f0abddbc851eaa7dcb688af6075a5))
* vendor JetBrains' use-modern-go skill, with a task to re-sync it ([8a17e4f](https://github.com/jacaudi/tricorder/commit/8a17e4ff095db1ec619feb24a1f4d6db90d5af62))


### Bug Fixes

* apply the tricorder-mcp review ([db600ca](https://github.com/jacaudi/tricorder/commit/db600cadb0b8f6765aa985341729917861d4c41c))
* close the re-review's link-check, merge-key and line-ending gaps ([0c16ab6](https://github.com/jacaudi/tricorder/commit/0c16ab69963358a221db1cebc2fec54803636842))
* **cmdlayout:** commit the bin/ fixture the root gitignore swallowed ([#26](https://github.com/jacaudi/tricorder/issues/26)) ([1829fdf](https://github.com/jacaudi/tricorder/commit/1829fdfed6ca2a0f33c145707a950f3e387f6442))
* **gate:** fail open checks closed, scope globals by name, and steady the shutdown test ([#37](https://github.com/jacaudi/tricorder/issues/37)) ([05f4881](https://github.com/jacaudi/tricorder/commit/05f48818cd9e7d5b30941bc7227ff2c956d6e6d3)), closes [#38](https://github.com/jacaudi/tricorder/issues/38)
* **lint:** stop contradictory and false reports in newval, lockdefer and txrollback ([#35](https://github.com/jacaudi/tricorder/issues/35)) ([bf2c1f0](https://github.com/jacaudi/tricorder/commit/bf2c1f06b6055ab5474ad0363756afeaf49c8763))
* re-sync the go-standards skill reference with main ([cf8a9eb](https://github.com/jacaudi/tricorder/commit/cf8a9ebac3e3d5c40979c3c7825ffd79220d73b4))
* report http.Serve and http.Server.Serve as plaintext listeners (GS-55) ([ce259c2](https://github.com/jacaudi/tricorder/commit/ce259c2d589816777b86cae6b7fc90fcb0df9adf))

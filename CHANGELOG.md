# Changelog

## [1.1.0](https://github.com/jacaudi/tricorder/compare/v1.0.0...v1.1.0) (2026-12-16)


### Features

* **plugin:** ship tricorder as a Claude Code and OpenCode plugin, replacing tricorder mcp, the image and the chart ([#182](https://github.com/jacaudi/tricorder/issues/182)) ([6a791bb](https://github.com/jacaudi/tricorder/commit/6a791bb09f166d314e48e775bdc8dced0604ece2))


### Bug Fixes

* **lockdefer:** report a deferred Unlock that runs at return on an unlocked mutex ([#185](https://github.com/jacaudi/tricorder/issues/185)) ([04f4a2b](https://github.com/jacaudi/tricorder/commit/04f4a2b374dd57fb9e5465a2ce05b9556e59b311)), closes [#137](https://github.com/jacaudi/tricorder/issues/137)


### Dependencies

* **dockerfile:** upgrading golang from a9a4851 to 7e64013 ([#177](https://github.com/jacaudi/tricorder/issues/177)) ([62450ac](https://github.com/jacaudi/tricorder/commit/62450acc6674d2ebade209237ac3412647cd4f50))
* **github-releases:** upgrading helm/helm from v4.3.2 to v4.3.3 ([#173](https://github.com/jacaudi/tricorder/issues/173)) ([a42cb56](https://github.com/jacaudi/tricorder/commit/a42cb56be4580c956ba4164234e57b1094176a60))
* **gomod:** upgrading github.com/modelcontextprotocol/go-sdk from v1.9.0 to v1.9.1 ([#176](https://github.com/jacaudi/tricorder/issues/176)) ([33f7059](https://github.com/jacaudi/tricorder/commit/33f70599f8f308337386915f9d07d1aa3ea85410))
* **gomod:** upgrading go from 1.27.4 to 1.27.5 [SECURITY] ([#175](https://github.com/jacaudi/tricorder/issues/175)) ([58e23d0](https://github.com/jacaudi/tricorder/commit/58e23d0e72572e871d34c408260f0fe0517869ad))
* **go:** upgrading go-toolchain (minor) ([#168](https://github.com/jacaudi/tricorder/issues/168)) ([ad44470](https://github.com/jacaudi/tricorder/commit/ad4447085d3e00c4642ef7df03e84cd37ee28889))


### Standards

* **standards:** align go-standards with the 2026-12-12 rulings ([#183](https://github.com/jacaudi/tricorder/issues/183)) ([7a81bf8](https://github.com/jacaudi/tricorder/commit/7a81bf874618eb7b9a8155bc6ee8f3e1495e8175))

## [1.0.0](https://github.com/jacaudi/tricorder/compare/v0.8.5...v1.0.0) (2026-12-09)


### Features

* **config:** check errors and dot imports in tests, keep the OTel SDK in cmd/ ([#164](https://github.com/jacaudi/tricorder/issues/164)) ([b7fc54e](https://github.com/jacaudi/tricorder/commit/b7fc54e2b44fe0488493205259e13916f1522fc2)), closes [#153](https://github.com/jacaudi/tricorder/issues/153)
* **config:** go.yaml.in/yaml/v4 for YAML, sigs.k8s.io/yaml for Kubernetes types ([#163](https://github.com/jacaudi/tricorder/issues/163)) ([90d4e77](https://github.com/jacaudi/tricorder/commit/90d4e77169a86ef3a563cd63ea105eb62518f1fa))
* **fieldiface:** report an exported struct field whose type is an unexported interface ([#167](https://github.com/jacaudi/tricorder/issues/167)) ([5bc574e](https://github.com/jacaudi/tricorder/commit/5bc574e449cf17e358c8fab0a5ac7f0e7e61e4c3)), closes [#160](https://github.com/jacaudi/tricorder/issues/160)
* **mcp:** derive GOMEMLIMIT on the HTTP path and drop the chart's 48MiB ([#166](https://github.com/jacaudi/tricorder/issues/166)) ([d1ab695](https://github.com/jacaudi/tricorder/commit/d1ab6953c43568bd88431adc969af61db4dcd809)), closes [#158](https://github.com/jacaudi/tricorder/issues/158)


### Bug Fixes

* **config:** build with golangci-lint v2.15.0 and drop the errors.AsType exclusion ([#138](https://github.com/jacaudi/tricorder/issues/138)) ([164f9df](https://github.com/jacaudi/tricorder/commit/164f9dfb8f1e2a0b01358171cf43ad5eb765fda6)), closes [#128](https://github.com/jacaudi/tricorder/issues/128)
* **lockdefer:** count only sure deferred unlocks as deferred twice ([#148](https://github.com/jacaudi/tricorder/issues/148)) ([97b56fa](https://github.com/jacaudi/tricorder/commit/97b56fa648d4fe4ef024054de55e2a521c51629d)), closes [#139](https://github.com/jacaudi/tricorder/issues/139)
* **lockdefer:** report an Unlock while its deferred Unlock is pending ([#140](https://github.com/jacaudi/tricorder/issues/140)) ([6d24ae4](https://github.com/jacaudi/tricorder/commit/6d24ae4cf0cd2b1cc2ff51723b7c7ca5cddb1fa0)), closes [#126](https://github.com/jacaudi/tricorder/issues/126)
* **strenumcodec:** allow MarshalText beside UnmarshalText on a string enum ([#165](https://github.com/jacaudi/tricorder/issues/165)) ([21b8cd7](https://github.com/jacaudi/tricorder/commit/21b8cd76b8f0310e485eb40b4201db1b303422b6)), closes [#150](https://github.com/jacaudi/tricorder/issues/150)


### Dependencies

* **dockerfile:** upgrading golang from 45a6381 to a9a4851 ([#162](https://github.com/jacaudi/tricorder/issues/162)) ([d758052](https://github.com/jacaudi/tricorder/commit/d758052134e6be816806c61275b03c6a5f588e30))
* **dockerfile:** upgrading golang from 6c84d96 to 45a6381 ([#149](https://github.com/jacaudi/tricorder/issues/149)) ([a761032](https://github.com/jacaudi/tricorder/commit/a761032eef698145a5878af68480f8dc64f9b7cd))


### Standards

* **standards:** apply the decided deviation changes to the standards text ([#156](https://github.com/jacaudi/tricorder/issues/156)) ([c432993](https://github.com/jacaudi/tricorder/commit/c43299315a5a489be4e371a9c42b5a029041cd56)), closes [#151](https://github.com/jacaudi/tricorder/issues/151)
* **standards:** clone §14.1's slog record and finish §13.1's shutdown ([#147](https://github.com/jacaudi/tricorder/issues/147)) ([34f7ad8](https://github.com/jacaudi/tricorder/commit/34f7ad8a899b79382d4d648c7858acfb9d2d5cd9)), closes [#146](https://github.com/jacaudi/tricorder/issues/146)
* **standards:** every banned library names an approved replacement ([#157](https://github.com/jacaudi/tricorder/issues/157)) ([290883b](https://github.com/jacaudi/tricorder/commit/290883be70e97ae3bce915e8319418c53e017846)), closes [#152](https://github.com/jacaudi/tricorder/issues/152)
* **standards:** retire §17 in favour of release-please's CHANGELOG ([#161](https://github.com/jacaudi/tricorder/issues/161)) ([9de38a4](https://github.com/jacaudi/tricorder/commit/9de38a43ebb12b369eefc7469482d0ee59419e70)), closes [#155](https://github.com/jacaudi/tricorder/issues/155)


### Documentation

* **readme:** state the surface 1.x keeps stable ([#145](https://github.com/jacaudi/tricorder/issues/145)) ([75204a6](https://github.com/jacaudi/tricorder/commit/75204a6e66a4c68fe040e96d5628881aba7d74da)), closes [#142](https://github.com/jacaudi/tricorder/issues/142)
* **roadmap:** cut it to history and a pointer to the v1.0.0 milestone ([#144](https://github.com/jacaudi/tricorder/issues/144)) ([106594e](https://github.com/jacaudi/tricorder/commit/106594ef9f7060f2f4259387bc874038f2c9c317)), closes [#130](https://github.com/jacaudi/tricorder/issues/130) [#116](https://github.com/jacaudi/tricorder/issues/116)


### Miscellaneous Chores

* **release:** release 1.0.0 ([#170](https://github.com/jacaudi/tricorder/issues/170)) ([cb6d30e](https://github.com/jacaudi/tricorder/commit/cb6d30ed0b7163abe469954c6e5ec5c6373415ba)), closes [#132](https://github.com/jacaudi/tricorder/issues/132)

## [0.8.5](https://github.com/jacaudi/tricorder/compare/v0.8.4...v0.8.5) (2026-12-08)


### Bug Fixes

* **stmtident:** answer lockdefer and txrollback path questions on go/cfg ([#125](https://github.com/jacaudi/tricorder/issues/125)) ([0a04cae](https://github.com/jacaudi/tricorder/commit/0a04cae1c16691fd055417546223dd0503dc867e)), closes [#85](https://github.com/jacaudi/tricorder/issues/85)

## [0.8.4](https://github.com/jacaudi/tricorder/compare/v0.8.3...v0.8.4) (2026-12-07)


### Bug Fixes

* **standards:** cite go-standards §10's subsections in lint messages and references ([#101](https://github.com/jacaudi/tricorder/issues/101)) ([a787f84](https://github.com/jacaudi/tricorder/commit/a787f8477e78c342ebf2e199a2b1966ef7f45cce)), closes [#29](https://github.com/jacaudi/tricorder/issues/29)


### Dependencies

* upgrading astral-sh/setup-uv from v10.4.1 to v10.4.2 ([#109](https://github.com/jacaudi/tricorder/issues/109)) ([d12a7e5](https://github.com/jacaudi/tricorder/commit/d12a7e5f4b2197bb9f5ed751f637ab7cdaf9ef95))

## [0.8.3](https://github.com/jacaudi/tricorder/compare/v0.8.2...v0.8.3) (2026-12-05)


### Bug Fixes

* boolassert's False and HasSuffix, lockdefer's goto loops and gotos out of blocks ([#86](https://github.com/jacaudi/tricorder/issues/86)) ([1614e1c](https://github.com/jacaudi/tricorder/commit/1614e1c30b92759901d55e6fae14af2af637927b)), closes [#13](https://github.com/jacaudi/tricorder/issues/13)
* **lockdefer:** close the loop rule's misses and false reports ([#82](https://github.com/jacaudi/tricorder/issues/82)) ([4f0a525](https://github.com/jacaudi/tricorder/commit/4f0a52577bbb5169ce53e02698ce7de866d9eb58)), closes [#15](https://github.com/jacaudi/tricorder/issues/15)
* **txrollback:** report a deferred Rollback in a loop that keeps the transaction open ([#83](https://github.com/jacaudi/tricorder/issues/83)) ([42b0367](https://github.com/jacaudi/tricorder/commit/42b03677692f6fcc31a6a8f104a0edb9bfa53e4e)), closes [#14](https://github.com/jacaudi/tricorder/issues/14)


### Dependencies

* upgrading astral-sh/setup-uv from v10.4.0 to v10.4.1 ([#88](https://github.com/jacaudi/tricorder/issues/88)) ([c57e729](https://github.com/jacaudi/tricorder/commit/c57e729bd18070069a1d34a605f3878e11b8f972))

## [0.8.2](https://github.com/jacaudi/tricorder/compare/v0.8.1...v0.8.2) (2026-12-04)


### Bug Fixes

* **deps:** raise golang.org/x/text to v0.41.0 for GO-2026-5970 and GO-2026-6629 ([#77](https://github.com/jacaudi/tricorder/issues/77)) ([cb2aa2c](https://github.com/jacaudi/tricorder/commit/cb2aa2c7329253781ad535d4ae1e8ea64318142f))
* **mcp:** stop holding a stdio client's EOF for a call it cancelled ([#80](https://github.com/jacaudi/tricorder/issues/80)) ([7794498](https://github.com/jacaudi/tricorder/commit/77944986a2394d257dff436e274076d4210eb37f))


### Dependencies

* upgrading actions/setup-node from v7.1.0 to v7.2.0 ([#48](https://github.com/jacaudi/tricorder/issues/48)) ([77d53b3](https://github.com/jacaudi/tricorder/commit/77d53b386695e6e5848ebab95f16a72cf1b876cd))
* upgrading docker/dockerfile from 1.7 to 1.29 ([#47](https://github.com/jacaudi/tricorder/issues/47)) ([e5b6813](https://github.com/jacaudi/tricorder/commit/e5b681385b17d14f8e10bb49cbfc854dc8ef18e2))
* upgrading github.com/modelcontextprotocol/go-sdk from v1.8.0 to v1.9.0 ([#49](https://github.com/jacaudi/tricorder/issues/49)) ([cd7fefd](https://github.com/jacaudi/tricorder/commit/cd7fefd2dbfbfc1fefd763104601bf892ee35e4d))

## [0.8.1](https://github.com/jacaudi/tricorder/compare/v0.8.0...v0.8.1) (2026-12-03)


### Bug Fixes

* **cmd:** name the environment when a value without a config file does not decode ([#62](https://github.com/jacaudi/tricorder/issues/62)) ([f93577a](https://github.com/jacaudi/tricorder/commit/f93577af4995552dc841000077515ee1c869fde1)), closes [#57](https://github.com/jacaudi/tricorder/issues/57)
* **cmd:** suggest close subcommands, exit 2 on unknown help topics and name module's unbound flag ([#56](https://github.com/jacaudi/tricorder/issues/56)) ([b407823](https://github.com/jacaudi/tricorder/commit/b407823c7276ffc1d0682f829f0e82928678b620)), closes [#36](https://github.com/jacaudi/tricorder/issues/36)
* **image:** label the image with its stamped version and keep unknown local build stamps ([#55](https://github.com/jacaudi/tricorder/issues/55)) ([1c7ebcf](https://github.com/jacaudi/tricorder/commit/1c7ebcf075d63e6fcba6bc4fa1de92b49df271d0)), closes [#40](https://github.com/jacaudi/tricorder/issues/40)
* **mcp:** answer requests already read before ending a stdio session on EOF ([#61](https://github.com/jacaudi/tricorder/issues/61)) ([4af9944](https://github.com/jacaudi/tricorder/commit/4af9944442b67aa752c3a048c46748b6218491f5)), closes [#40](https://github.com/jacaudi/tricorder/issues/40)
* **mcp:** let a second signal end a stuck stdio shutdown ([#63](https://github.com/jacaudi/tricorder/issues/63)) ([5bd6da3](https://github.com/jacaudi/tricorder/commit/5bd6da3e86983ec83efa7672b03a0d480b62525c))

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

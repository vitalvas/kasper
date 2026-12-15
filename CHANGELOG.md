# Changelog

## [1.2.2](https://github.com/vitalvas/kasper/compare/v1.2.1...v1.2.2) (2026-12-15)


### Bug Fixes

* **mux:** add signed int64 route macro documented as int64 ([a7377fe](https://github.com/vitalvas/kasper/commit/a7377fefb9f98dc0130162aba3848c945210e345))

## [1.2.1](https://github.com/vitalvas/kasper/compare/v1.2.0...v1.2.1) (2026-12-14)


### Bug Fixes

* **openapi:** generate valid operations for optional path variants ([71b8ab4](https://github.com/vitalvas/kasper/commit/71b8ab4aa9d0303bcf7db9a96c92e05fbdaedb72))

## [1.2.0](https://github.com/vitalvas/kasper/compare/v1.1.0...v1.2.0) (2026-12-12)


### Features

* **mux:** add optional route params with OpenAPI path expansion ([f673dae](https://github.com/vitalvas/kasper/commit/f673dae8d6a35fe8c4479577e3f5ae09e33cfd71))
* **mux:** add SourceIP route matcher and bump x/net ([2951a53](https://github.com/vitalvas/kasper/commit/2951a53b2e217b9e33a2e5eddd086bed604f3659))

## [1.1.0](https://github.com/vitalvas/kasper/compare/v1.0.0...v1.1.0) (2026-11-11)


### Features

* **httpsig:** expose verified key ID to handlers via context ([e4b0765](https://github.com/vitalvas/kasper/commit/e4b0765036945d60e78e83fa673d1c056f6f5a28))

## [1.0.0](https://github.com/vitalvas/kasper/compare/v0.29.0...v1.0.0) (2026-10-28)


### Features

* add security policy ([76257ce](https://github.com/vitalvas/kasper/commit/76257ce4ef95944eb2f491251934e3733d2db4b2))
* add websocket challenge-key validator and write-deadline lock ([2362151](https://github.com/vitalvas/kasper/commit/236215164968313bb483a9bf2e20eb6ba8b61ba4))
* exclude examples from codecov coverage report ([9710131](https://github.com/vitalvas/kasper/commit/9710131afcdbb50458878229429c578fe054aafb))
* export inline errors as sentinels for errors.Is matching ([0bf405c](https://github.com/vitalvas/kasper/commit/0bf405cff9ee4637b8439098a89cf387ae1484bd))
* export sentinel errors and apply code-policy cleanups ([1a9cc7f](https://github.com/vitalvas/kasper/commit/1a9cc7fcb9346d8d31cea11a3e6cbb9391b6dab8))
* pass request to basicauth ValidateFunc for request-aware auth ([d517f1b](https://github.com/vitalvas/kasper/commit/d517f1bf04094f4d49fead8a8acec79ad69ca3ab))
* thread context through privacypass NonceCache and VerifyToken ([c0d4b81](https://github.com/vitalvas/kasper/commit/c0d4b81d2f44054e2dd98023a83c109ba42c3ef2))


### Bug Fixes

* add FutureSkew tests for SignedCookie ([7928aeb](https://github.com/vitalvas/kasper/commit/7928aeb7c3042c7e9b509366f6cd98b5dd93dd9e))
* document exported fields and consts in e2ee, muxhandlers, openapi ([951b8c6](https://github.com/vitalvas/kasper/commit/951b8c6a3c77c5259f1c883b85991c62d6057615))
* harden input validation and trust boundaries across packages ([b6c776c](https://github.com/vitalvas/kasper/commit/b6c776c264c6e371cee9cde7bce1d436bd719e3c))
* use request context for access log slog emission ([a58ab9c](https://github.com/vitalvas/kasper/commit/a58ab9cff4b59ff28ee6a6807c9fe4b38fd06af4))


### Miscellaneous Chores

* force release version 1.0.0 ([3aec957](https://github.com/vitalvas/kasper/commit/3aec957ea84f931234f740b779c113f9fa13458c))

## [0.29.0](https://github.com/vitalvas/kasper/compare/v0.28.0...v0.29.0) (2026-10-21)


### Features

* **websocket:** add CloseNow, Ping, timeout option and RFC fixes ([ac73adf](https://github.com/vitalvas/kasper/commit/ac73adf76aa60a34db2d18e1d302e131bcdf5980))
* **wsmux:** add websocket stream multiplexing ([4765f54](https://github.com/vitalvas/kasper/commit/4765f5445efac19c34b3656ce2375b21cb9bfa38))


### Bug Fixes

* **lint:** drop redundant var type annotations ([10a9763](https://github.com/vitalvas/kasper/commit/10a97637d52222247d303322f07a2f908e39ccf7))
* **websocket:** connection closing ([1b3b06a](https://github.com/vitalvas/kasper/commit/1b3b06a7813dff6eb3d0886138248168aa291c99))
* **wsmux:** small fixes ([743f56e](https://github.com/vitalvas/kasper/commit/743f56e5979940fb8e25f348ae5aea16466a51c4))

## [0.28.0](https://github.com/vitalvas/kasper/compare/v0.27.0...v0.28.0) (2026-10-15)


### Features

* **muxhandlers:** add connection ID middleware and tracking ([67b1b49](https://github.com/vitalvas/kasper/commit/67b1b49c3025156a75f6598150e299e685ac77cd))
* **muxhandlers:** pass context and conn to ConnID GenerateFunc ([c7167ff](https://github.com/vitalvas/kasper/commit/c7167ff74d1be3159b0f9c97f8cb2fa2cc5afa78))

## [0.27.0](https://github.com/vitalvas/kasper/compare/v0.26.0...v0.27.0) (2026-10-12)


### Features

* move module path to go.vitalvas.com/kasper ([1d59fe5](https://github.com/vitalvas/kasper/commit/1d59fe52a0d29d2f220ff448e2ba4056bfce3c5c))


### Bug Fixes

* update benchmarks module to go.vitalvas.com/kasper path ([6cdbbbc](https://github.com/vitalvas/kasper/commit/6cdbbbcba10cd0b5aa33cda681b322d6e4e16cb6))

## [0.26.0](https://github.com/vitalvas/kasper/compare/v0.25.1...v0.26.0) (2026-10-09)


### Features

* **httpsig:** add RFC 9421 response signing and mux middleware ([1d02d1b](https://github.com/vitalvas/kasper/commit/1d02d1b06b6c643d40f3fcdb8b5d7542acdc1623))

## [0.25.1](https://github.com/vitalvas/kasper/compare/v0.25.0...v0.25.1) (2026-10-09)


### Bug Fixes

* require Go 1.27 and migrate off unmaintained gopkg.in/yaml.v3 ([1967052](https://github.com/vitalvas/kasper/commit/1967052fc0746f442a1247b73a57a3f1b84801b1))

## [0.25.0](https://github.com/vitalvas/kasper/compare/v0.24.0...v0.25.0) (2026-09-29)


### Features

* add Content-Digest middleware and parse httpsig via sfv ([908acc4](https://github.com/vitalvas/kasper/commit/908acc4de48687dc9ef3612e1df2ba065eded8c3))
* bump go to 1.27 and adopt stdlib uuid ([8e44f78](https://github.com/vitalvas/kasper/commit/8e44f786bf8e8bf60eab0bb60d6c48f14c35ec12))
* **csrf:** add session binding, strict origin, and trusted host ([591faac](https://github.com/vitalvas/kasper/commit/591faac14cc285538785d4db0b9fa4bb94258af2))
* **mux:** cap slice and map bind allocations ([2ef4b0e](https://github.com/vitalvas/kasper/commit/2ef4b0e10113725fbb24bdae55d322539a1e590f))
* **muxhandlers:** add RFC 7239 Forwarded parser ([34b4f2c](https://github.com/vitalvas/kasper/commit/34b4f2c72c04e54085d3c5da21aa711bc7bce680))
* **privacypass:** add RFC 9578 Blind RSA tokens ([cbc14de](https://github.com/vitalvas/kasper/commit/cbc14de43c09460a659042ad33182bd179783978))
* **sfv:** add RFC 9651 structured field values parser ([e508a88](https://github.com/vitalvas/kasper/commit/e508a8832a12056c6ba757b7f10f57b82a655c8a))


### Bug Fixes

* correct parsing, authentication, and HTTP middleware bugs ([09ed4d9](https://github.com/vitalvas/kasper/commit/09ed4d91e332670f855379c8b02060a2ff525dcc))
* **e2ee:** fail closed when replay cache is nil ([3b8ce5f](https://github.com/vitalvas/kasper/commit/3b8ce5f97b0b0e3bfbebce652dc173d2b1c9544e))

## [0.24.0](https://github.com/vitalvas/kasper/compare/v0.23.0...v0.24.0) (2026-06-24)


### Features

* **openapi:** add Schemaer interface and RefType for oneOf unions ([adb10f7](https://github.com/vitalvas/kasper/commit/adb10f7dfb967551009383fcc27b0baaa6031916))

## [0.23.0](https://github.com/vitalvas/kasper/compare/v0.22.1...v0.23.0) (2026-06-24)


### Features

* **mux:** add VarStruct to decode route variables into a struct ([23970d6](https://github.com/vitalvas/kasper/commit/23970d6a7df798387513441186a3123ae88cb7e9))

## [0.22.1](https://github.com/vitalvas/kasper/compare/v0.22.0...v0.22.1) (2026-06-14)


### Bug Fixes

* **websocket:** send single-frame messages with FIN bit set ([a935368](https://github.com/vitalvas/kasper/commit/a93536891559e44e8d88ae3e3e8d8dec80c7c9bd))

## [0.22.0](https://github.com/vitalvas/kasper/compare/v0.21.0...v0.22.0) (2026-06-14)


### Features

* **e2ee:** add end-to-end HTTP payload encryption package ([1b2adc7](https://github.com/vitalvas/kasper/commit/1b2adc716c041eef884fecae2e5def72e40c1882))

## [0.21.0](https://github.com/vitalvas/kasper/compare/v0.20.0...v0.21.0) (2026-06-11)


### Features

* **openapi:** add SpecFromDocuments to serve merged documents via Handle ([c719440](https://github.com/vitalvas/kasper/commit/c719440de506b9b42ecfd98b9f2ec5b006ffee51))
* **openapi:** add struct-based query params and content-type-aware xml tags ([72442a4](https://github.com/vitalvas/kasper/commit/72442a4ae3a1f1b68cbdf2636b10717da4279407))

## [0.20.0](https://github.com/vitalvas/kasper/compare/v0.19.0...v0.20.0) (2026-06-02)


### Features

* **muxhandlers:** add Health handler and fix content negotiation q=0 exclusion ([123a900](https://github.com/vitalvas/kasper/commit/123a900c020d170e363715387834ad5b9970d111))

## [0.19.0](https://github.com/vitalvas/kasper/compare/v0.18.2...v0.19.0) (2026-06-02)


### Features

* **openapi:** add constructor, modifier, composition, and validation helpers ([f75ef3a](https://github.com/vitalvas/kasper/commit/f75ef3a7756535b1f1d99e86d4e870caa8a6559b))


### Bug Fixes

* **openapi:** accept mutualTLS security schemes ([7ecf15c](https://github.com/vitalvas/kasper/commit/7ecf15caaf260b3de585cc8c1b9933816240a51b))

## [0.18.2](https://github.com/vitalvas/kasper/compare/v0.18.1...v0.18.2) (2026-06-02)


### Bug Fixes

* **mux:** reuse MIME content type constants across packages ([7ccb5ad](https://github.com/vitalvas/kasper/commit/7ccb5addd7ed09d794a01c006f89c8279ec8e2a6))

## [0.18.1](https://github.com/vitalvas/kasper/compare/v0.18.0...v0.18.1) (2026-06-02)


### Bug Fixes

* **mux:** support XML prolog and shared JSON/XML indent in ResponseConfig ([65a637a](https://github.com/vitalvas/kasper/commit/65a637ae2eee0c8eb98b23de472a73ac8b113cf9))

## [0.18.0](https://github.com/vitalvas/kasper/compare/v0.17.0...v0.18.0) (2026-06-02)


### Features

* **mux:** add ResponseConfig for custom content type and headers ([9672b9c](https://github.com/vitalvas/kasper/commit/9672b9cfe198c8365ba0e8f25461543493f5dcdc))

## [0.17.0](https://github.com/vitalvas/kasper/compare/v0.16.0...v0.17.0) (2026-05-20)


### Features

* **openapi:** add HandleConfig.InitOAuth for Swagger UI OAuth2 ([6b43589](https://github.com/vitalvas/kasper/commit/6b43589a8ec20fa24ff578d2a10f2c7904944299))

## [0.16.0](https://github.com/vitalvas/kasper/compare/v0.15.0...v0.16.0) (2026-05-20)


### Features

* **muxhandlers:** add NELMiddleware ([3a7d7b4](https://github.com/vitalvas/kasper/commit/3a7d7b46c69f066b03afce052668d2edfdd740c4))
* **openapi:** add RouteGroup.Group for nested groups ([2223277](https://github.com/vitalvas/kasper/commit/22232771590fd2176f3cb991ef7d99f66e87f7bd))

## [0.15.0](https://github.com/vitalvas/kasper/compare/v0.14.0...v0.15.0) (2026-05-16)


### Features

* **muxhandlers:** add AccessLogMiddleware ([caa1872](https://github.com/vitalvas/kasper/commit/caa18722ecf745f14186be5fb718f87c52f0ce5c))
* **muxhandlers:** add GracefulShutdownMiddleware ([8cb678d](https://github.com/vitalvas/kasper/commit/8cb678db5e9b21dd666055adae29a67f8af9301a))
* **muxhandlers:** add HTCPCP-TEA middleware ([f55d3b9](https://github.com/vitalvas/kasper/commit/f55d3b9d837018048c9d198c0329daa9bc060631))
* **muxhandlers:** add MaintenanceModeMiddleware ([2633a8f](https://github.com/vitalvas/kasper/commit/2633a8ff564cb75490fe10ecccb010827d697b1a))
* **muxhandlers:** add NoCacheMiddleware ([4ab7b29](https://github.com/vitalvas/kasper/commit/4ab7b295695a4238affcc343570b8494a3983ec8))


### Bug Fixes

* **mux:** align routing with RFC 9110 / 9111 / 9112 ([98394a9](https://github.com/vitalvas/kasper/commit/98394a9be032791a790c0618018c3e1b3069d201))
* **muxhandlers:** correctness fixes on the new middleware ([2e55e4e](https://github.com/vitalvas/kasper/commit/2e55e4ef724df0d2c0d95fb3b4a8f5633566ea27))

## [0.14.0](https://github.com/vitalvas/kasper/compare/v0.13.2...v0.14.0) (2026-05-14)


### Features

* **openapi:** use form struct tags for form content type schemas ([8d137b9](https://github.com/vitalvas/kasper/commit/8d137b9b58d2ca56bd512b58c8aa57bf07a9058b))

## [0.13.2](https://github.com/vitalvas/kasper/compare/v0.13.1...v0.13.2) (2026-05-13)


### Bug Fixes

* **mux:** use subrouter MethodNotAllowedHandler on method mismatch ([39a7023](https://github.com/vitalvas/kasper/commit/39a70230f0fa44325d20afd73c0cd14b7dc0e927))

## [0.13.1](https://github.com/vitalvas/kasper/compare/v0.13.0...v0.13.1) (2026-05-07)


### Bug Fixes

* **mux:** apply route middleware once when subrouter dispatches ([dc31cce](https://github.com/vitalvas/kasper/commit/dc31cce183515724514cba04dc491a6d0c521c6d))

## [0.13.0](https://github.com/vitalvas/kasper/compare/v0.12.0...v0.13.0) (2026-05-07)


### Features

* **csrf:** add CSRF protection middleware ([24687e8](https://github.com/vitalvas/kasper/commit/24687e82233a3150c439b99db9023b0cc86a4464))
* **mux:** add HTML template response helpers ([a1b3472](https://github.com/vitalvas/kasper/commit/a1b347226b559ee8a47b2280edfc2e9fae795b43))
* **mux:** add Reverse and Scheme request helpers ([62dcf03](https://github.com/vitalvas/kasper/commit/62dcf03862564b702290627b206a81e78cc4c64f))
* **securecookie:** add SignedCookie for HMAC-only signing ([3cfa377](https://github.com/vitalvas/kasper/commit/3cfa3777953013e439c29a961d2de0b4212b1d37))

## [0.12.0](https://github.com/vitalvas/kasper/compare/v0.11.2...v0.12.0) (2026-04-07)


### Features

* **websocket:** add ping payload, message type policy, server ping/pong controls, and frame size limit ([fa00b92](https://github.com/vitalvas/kasper/commit/fa00b920516d0f246498a3e7da37d233423a68b4))

## [0.11.2](https://github.com/vitalvas/kasper/compare/v0.11.1...v0.11.2) (2026-04-07)


### Bug Fixes

* **websocket:** fix StartKeepalive closing connection despite server responding to pings ([332ab0d](https://github.com/vitalvas/kasper/commit/332ab0de76fef9566f0c306aac4b2d09869ef50d))

## [0.11.1](https://github.com/vitalvas/kasper/compare/v0.11.0...v0.11.1) (2026-04-07)


### Bug Fixes

* **websocket:** preserve custom header key casing in handshake ([3f6eda7](https://github.com/vitalvas/kasper/commit/3f6eda7d38928855b2dd475d22b3d536722a29f6))

## [0.11.0](https://github.com/vitalvas/kasper/compare/v0.10.0...v0.11.0) (2026-04-03)


### Features

* **securecookie:** add authenticated encrypted cookie package ([5ac44b8](https://github.com/vitalvas/kasper/commit/5ac44b8ab5bce876a6a614a3d174abfdf916f73c))
* **securecookie:** add fuzz tests, benchmarks, and pool flate writers ([62441bd](https://github.com/vitalvas/kasper/commit/62441bd7ada123db9f0f888b83ee5776deb43815))


### Bug Fixes

* resolve function signature and composite literal violations ([b8c5969](https://github.com/vitalvas/kasper/commit/b8c5969396b5e5eeaf7873727ca0acd62320928a))
* **securecookie:** cover error branches in compress and cipher init ([70bfb35](https://github.com/vitalvas/kasper/commit/70bfb357d65365dbe194d7bb322be00a774210dd))
* **securecookie:** remove cookie name from API, fix error handling ([44264de](https://github.com/vitalvas/kasper/commit/44264dee770d2cb55e3665b814c35b8ef2076b9a))

## [0.10.0](https://github.com/vitalvas/kasper/compare/v0.9.0...v0.10.0) (2026-03-24)


### Features

* **blindrsa:** add RSA Blind Signatures package (RFC 9474) ([9a79c85](https://github.com/vitalvas/kasper/commit/9a79c85ed4cb024479afb9b9749c2d9406048de8))

## [0.9.0](https://github.com/vitalvas/kasper/compare/v0.8.1...v0.9.0) (2026-03-18)


### Features

* **muxhandlers:** add PathPrefix and Aliases to StaticFilesHandler ([c3f94da](https://github.com/vitalvas/kasper/commit/c3f94daeccf3bdc23939d2572fd76d7f4710d8a3))


### Bug Fixes

* replace string concatenation with fmt.Sprintf and remove stdlib wrappers ([f3af66e](https://github.com/vitalvas/kasper/commit/f3af66e51a0c9fedcb5354c0bcda029d64ead68d))

## [0.8.1](https://github.com/vitalvas/kasper/compare/v0.8.0...v0.8.1) (2026-03-17)


### Bug Fixes

* **muxhandlers:** replace ProfilerHandler with RegisterProfiler for custom mount prefix support ([311413e](https://github.com/vitalvas/kasper/commit/311413ef06c663e0c8e0f8ddbffe7adf6f9f3cae))

## [0.8.0](https://github.com/vitalvas/kasper/compare/v0.7.0...v0.8.0) (2026-03-17)


### Features

* **muxhandlers:** add RedirectMiddleware for path-based redirects ([38ce3d3](https://github.com/vitalvas/kasper/commit/38ce3d3cf4c62972fa85858c29d3b20a21f2e9d7))
* **openapi:** add constants for Format, Parameter, Security, and OpenAPI version ([78eaed3](https://github.com/vitalvas/kasper/commit/78eaed3289a75fb05d9341d59dfd015193657a27))
* **openapi:** add SchemaType constants and use them across codebase ([e427620](https://github.com/vitalvas/kasper/commit/e427620dc8f171ef57a42da22081d2ac8497a142))

## [0.7.0](https://github.com/vitalvas/kasper/compare/v0.6.0...v0.7.0) (2026-03-16)


### Features

* **mux:** add BindQuery, BindForm, EncodeQuery, EncodeForm with nested structs, maps, and metadata cache ([92922a2](https://github.com/vitalvas/kasper/commit/92922a2535b6fcf5d0b9c423709405e2f8ba952d))
* **muxhandlers:** add /debug/vars expvar endpoint to ProfilerHandler ([d9b7ff4](https://github.com/vitalvas/kasper/commit/d9b7ff4b95d0b77b48da3d5a0fd9210721ac42e0))
* **muxhandlers:** add AcceptPatchMiddleware for OPTIONS with Accept-Patch header (RFC 5789) ([d01d5dc](https://github.com/vitalvas/kasper/commit/d01d5dca804960ef4978926c33a65b05c9d680ee))
* **muxhandlers:** add BearerAuthMiddleware for RFC 6750 token authentication ([782fdfa](https://github.com/vitalvas/kasper/commit/782fdfaf40a679e12294d7ac01d5fe0c4ae47225))
* **muxhandlers:** add CanonicalHostMiddleware for host and scheme redirect ([884c6b7](https://github.com/vitalvas/kasper/commit/884c6b7fff36414213609c9fb9e4103664b3b7eb))
* **muxhandlers:** add ContentNegotiationMiddleware for RFC 9110 Accept parsing ([64b7c12](https://github.com/vitalvas/kasper/commit/64b7c1274e2878e225ea9464551ef165af02374f))
* **muxhandlers:** add EarlyHintsMiddleware for RFC 8297 resource preloading ([e6f2b7a](https://github.com/vitalvas/kasper/commit/e6f2b7a5390ddadea19e1a392d5c80c96939cdb2))
* **muxhandlers:** add EnableETag to StaticFilesHandler for conditional requests ([6b521fc](https://github.com/vitalvas/kasper/commit/6b521fc60218efa3a253aeace0e1a4202ba4c9f8))
* **muxhandlers:** add IdempotencyMiddleware with pluggable store interface ([4171527](https://github.com/vitalvas/kasper/commit/4171527f794e2529eae822fd9731e519e8270b3f))
* **muxhandlers:** add LinksFunc to EarlyHintsMiddleware for per-request link computation ([ad1c378](https://github.com/vitalvas/kasper/commit/ad1c37846180b4d446d52e31ac4bf76f9c19708f))
* **muxhandlers:** add PatchRoutingMiddleware for PATCH content type validation and routing ([2e7570b](https://github.com/vitalvas/kasper/commit/2e7570b22264b71e1a3140ddf4891364b6c7fcba))
* **muxhandlers:** add WriteProblemDetails for RFC 9457 error responses ([4f709e9](https://github.com/vitalvas/kasper/commit/4f709e97d1e4fc787e2a101227ddbf046d4b703c))
* **muxhandlers:** enhance IdempotencyMiddleware with security, observability, and control features ([6a9d39e](https://github.com/vitalvas/kasper/commit/6a9d39e9475c233761b0cf13a6bcd43b865ec361))
* **openapi:** add ETag and If-None-Match support to schema endpoints ([4eeebe7](https://github.com/vitalvas/kasper/commit/4eeebe7b41c58942496ab794192f3092e0da72a2))


### Bug Fixes

* **mux,muxhandlers:** improve test coverage for edge cases and error paths ([f0e61f4](https://github.com/vitalvas/kasper/commit/f0e61f455e3bb2f0433c02567c5b6b291db75377))

## [0.6.0](https://github.com/vitalvas/kasper/compare/v0.5.0...v0.6.0) (2026-03-14)


### Features

* **mux:** add MetadataFunc and RequestMetadata for dynamic route metadata ([9e9a0ee](https://github.com/vitalvas/kasper/commit/9e9a0ee904974975cd1894cf29898c056ecb7998))
* **muxhandlers:** add IPAllowMiddleware for IP-based access control ([10744bc](https://github.com/vitalvas/kasper/commit/10744bc0be53cec510760fa1a93ad5832c1aa455))
* **muxhandlers:** add ProfilerHandler for net/http/pprof endpoints ([a1f85a2](https://github.com/vitalvas/kasper/commit/a1f85a2b9454e3c59780949d226448f9b39acf47))
* **muxhandlers:** add SunsetMiddleware for RFC 8594 Sunset header ([386009e](https://github.com/vitalvas/kasper/commit/386009ec4f3c54b133d3f825089b26eb1d55bafc))


### Bug Fixes

* **docs:** remove FastAPI reference and add SunsetMiddleware to README ([6ada714](https://github.com/vitalvas/kasper/commit/6ada714b4b7c4e38bdc679cbab55a09a83761ef4))

## [0.5.0](https://github.com/vitalvas/kasper/compare/v0.4.1...v0.5.0) (2026-03-03)


### Features

* **mux:** add common MIME content type constants ([e0c2d28](https://github.com/vitalvas/kasper/commit/e0c2d28e46af4e2fe8849a22a6134095070669ba))
* **openapi:** add SchemaDisabled constant and disable YAML schema by default ([66d452f](https://github.com/vitalvas/kasper/commit/66d452f2ea234c38f7c91b13e0ad6bf5610e538e))


### Bug Fixes

* **docs:** remove import paths from README section headings ([7ecf6f7](https://github.com/vitalvas/kasper/commit/7ecf6f7b517478ef33539e54a6303a0d849b99bd))

## [0.4.1](https://github.com/vitalvas/kasper/compare/v0.4.0...v0.4.1) (2026-02-26)


### Bug Fixes

* **websocket:** address 24 bugs across the websocket package ([3390e6b](https://github.com/vitalvas/kasper/commit/3390e6b38cf87e34b1886e2458efab7428ae8c75))
* **websocket:** reject unrequested extensions and improve test coverage to 99.2% ([b7a023c](https://github.com/vitalvas/kasper/commit/b7a023c4b4e3c14e6ada89d7e28031d548844977))

## [0.4.0](https://github.com/vitalvas/kasper/compare/v0.3.0...v0.4.0) (2026-02-24)


### Features

* **mux:** add Route() and Group() for inline subrouter definitions ([f020a1e](https://github.com/vitalvas/kasper/commit/f020a1eaf297328edb5489c2b89f3b798d765632))
* **mux:** add With() for inline middleware declaration ([1e235c1](https://github.com/vitalvas/kasper/commit/1e235c100e33223b5cef196614a613950745c40b))


### Bug Fixes

* linter warnings ([c70d7b3](https://github.com/vitalvas/kasper/commit/c70d7b3e36d30e31f06187d3dd45c26ee354a271))

## [0.3.0](https://github.com/vitalvas/kasper/compare/v0.2.0...v0.3.0) (2026-02-23)


### Features

* **mux:** add GetSchemes, GetHostRegexp, GetHeaders, and GetHeadersRegexp route inspection methods ([f5e612f](https://github.com/vitalvas/kasper/commit/f5e612f97964ee5d6821382f21dd07eebf9a469c))
* **mux:** add HandleJSON and HandleJSONResponse typed handlers ([b7cf03c](https://github.com/vitalvas/kasper/commit/b7cf03c4206289db69b18ed5a0c30422296c5da4))
* **mux:** add host port handling, input validation, metadata, route middleware, and docs ([6ab5be4](https://github.com/vitalvas/kasper/commit/6ab5be4313178a70b40e1a985de90bda4e9561a3))
* **mux:** add MetadataMap for setting route metadata from a map ([ddd87ad](https://github.com/vitalvas/kasper/commit/ddd87ad87412624b082e025ca1519993379503ea))
* **openapi:** add Namer interface, document helpers, and MergeDocuments ([09049c8](https://github.com/vitalvas/kasper/commit/09049c87eb9598cf40f18d3fc738787e72e990f6))
* **openapi:** add SwaggerUIConfig and make HandleConfig optional ([08df124](https://github.com/vitalvas/kasper/commit/08df12415bfab3b0e6b67c8bd51cf2f3d11df7cd))
* **openapi:** integrate IsBuildOnly, GetSchemes, and GetHeaders into spec generation ([cc60ab7](https://github.com/vitalvas/kasper/commit/cc60ab78ae16b3d8d49e41bcb294daac7103a206))

## [0.2.0](https://github.com/vitalvas/kasper/compare/v0.1.0...v0.2.0) (2026-02-22)


### Features

* **httpsig:** add HTTP Message Signatures (RFC 9421) package ([fe28e54](https://github.com/vitalvas/kasper/commit/fe28e54854eade52b8a0563cfedd654d683d0c55))
* **muxhandlers:** add method override and content-type check middleware ([404c804](https://github.com/vitalvas/kasper/commit/404c804978bda6591bcb418a36ec88077e1732ad))
* **muxhandlers:** add recovery, request ID, and request size limit middleware ([2713063](https://github.com/vitalvas/kasper/commit/27130635c3f9f5d80197e5ca9b48303eefc7d478))
* **muxhandlers:** add server and cache-control middleware ([d9886f5](https://github.com/vitalvas/kasper/commit/d9886f5c0aa85452375ac85c6acef0badbdc4ae2))
* **muxhandlers:** add static files handler with SPA fallback ([9a6c68f](https://github.com/vitalvas/kasper/commit/9a6c68ffbad4b72fb62eed3d8d7f1fca3c352a59))
* **muxhandlers:** add timeout, compression, and security headers middleware ([a4101a7](https://github.com/vitalvas/kasper/commit/a4101a7ef713c29f7facb16a2980c3f8c4be3e3c))


### Bug Fixes

* **muxhandlers:** pass request ID via context ([f394f39](https://github.com/vitalvas/kasper/commit/f394f39da043fd0d75613605a86cc848b451363d))
* **websocket:** enforce RFC 6455 masking, control frame RSV1, close payload, and NextWriter validation ([41dc0cd](https://github.com/vitalvas/kasper/commit/41dc0cde2ac9f790d4fd4b5bbd4fbea416af528b))

## [0.1.0](https://github.com/vitalvas/kasper/compare/v0.0.1...v0.1.0) (2026-02-20)


### Features

* add RFC 6455 compliant WebSocket implementation ([720f8c7](https://github.com/vitalvas/kasper/commit/720f8c75043a88db2dc71fcf20f3ba22d1a324f9))
* **mux:** add BindJSON and BindXML request binding helpers ([c43f1b3](https://github.com/vitalvas/kasper/commit/c43f1b35c44891381a8029144bd63269190c0942))
* **mux:** add domain macro with RFC 1035/1123 validation and varMatcher interface ([2eb4c60](https://github.com/vitalvas/kasper/commit/2eb4c60ee13ddb4f7f5a05b74a451777508f4b7b))
* **mux:** add drop-in replacement for gorilla/mux with optimized performance ([9039e58](https://github.com/vitalvas/kasper/commit/9039e58143324a2f017165c584fe87ce77cb1847))
* **mux:** add pattern macros and regexp cache for route variables ([e088d68](https://github.com/vitalvas/kasper/commit/e088d683ac8e31b144e54e0f3a22df13df35a609))
* **mux:** add ResponseJSON and ResponseXML response helpers ([0b4d258](https://github.com/vitalvas/kasper/commit/0b4d2582121271339ffea2860f81125d8c148dbf))
* **mux:** add subrouter NotFoundHandler, VarGet, and complete API docs ([00a8161](https://github.com/vitalvas/kasper/commit/00a8161286715df58e81eac7323f5d7679179219))
* **muxhandlers:** add Basic Auth middleware with RFC 7617 support ([0c7daea](https://github.com/vitalvas/kasper/commit/0c7daea259e2c05acf919bc92d7912f2f644289b))
* **muxhandlers:** add full CORS middleware with RFC-compliant protocol support ([dbe5de7](https://github.com/vitalvas/kasper/commit/dbe5de7a460954ceb6b7997ed9c9fe1ae53078e3))
* **muxhandlers:** add Proxy Headers middleware with trusted proxy validation ([31f1624](https://github.com/vitalvas/kasper/commit/31f162477be663682e48d6b74c34c4f005cc0cf9))
* **openapi:** add OpenAPI v3.1.0 specification generator ([e4bb315](https://github.com/vitalvas/kasper/commit/e4bb31537f69b48a95ae600377b0bcdbbb030cfb))
* **websocket:** add HTTP/2 support and unified HTTPClient configuration ([0450cdf](https://github.com/vitalvas/kasper/commit/0450cdf2258bc946177dc84000004559442eeac7))


### Bug Fixes

* **mux:** align API and behavior with gorilla/mux for drop-in compatibility ([fca356e](https://github.com/vitalvas/kasper/commit/fca356ef126efcd05c40c631db537c4fb3aebf5c))
* **mux:** fix RFC violations and add RFC reference comments ([8ba1013](https://github.com/vitalvas/kasper/commit/8ba101303f4292d1d799a907fb34d3e7c04efdb7))
* **openapi:** add spec references, fix schema collisions, YAML serialization, and operationId bugs ([662a763](https://github.com/vitalvas/kasper/commit/662a763222181a2c74a4141e079e60dc4c6d9cc5))
* **websocket:** add HTTP/2 WebSocket coverage for dialHTTP2 and upgradeHTTP2 ([4a6d7fd](https://github.com/vitalvas/kasper/commit/4a6d7fd3428736c8d73d7084c08b50d32ee0bfec))


### Performance Improvements

* **mux:** optimize dispatch hot path and add benchmarks ([a3487f3](https://github.com/vitalvas/kasper/commit/a3487f3ea72bf24441676a8bcf654105636874a8))

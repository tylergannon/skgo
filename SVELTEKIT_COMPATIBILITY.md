# SvelteKit compatibility journal

`skgo dev` uses native Vite/Kit rendering with application callbacks to Go.
The [development handoff](ephemeral/projects/dev-server/CONTINUE.md) records
focused browser checks and real session integration; development browser
behavior beyond the one client handoff check
(`example/web/tests/client-handoff.test.ts`) is not established. References to
earlier development runs below qualify the retired server, not this topology.

This journal records upstream releases reviewed for skgo, the Go contracts they
can affect, and the evidence for each adoption. A dependency pin or a successful
build alone does not establish compatibility. Go owns HTTP, server loads, remote
functions and actions. Production runs the renderer in Goja and needs Node only
at build time; development runs Kit's renderer in Node. Browser behavior and
prerender output also depend on upstream Kit code.

## Maintaining the journal

For every reviewed or adopted Kit release:

1. Verify the exact stable version and publication date against the official npm
   registry and SvelteKit release. Record links, the previous reviewed version,
   and whether the release is merely reviewed, locally validated, adopted on main,
   or published. Do not substitute a prerelease silently.
2. Compare the installed source or official tarballs across those exact versions.
   Review the release notes too, but distinguish aggregate major-release history
   from changes since skgo's actual baseline. Review routing and redirects,
   manifests/build output, server fetch, cookies, data/actions, remote functions,
   serialization, CSP/SSR and browser lifecycle behavior.
3. For each relevant change, record the Go impact, the code and contract tests
   added, or the source-backed reason no Go change is needed. Separate inherited
   upstream behavior from a Go implementation and from an unproved edge case.
4. Reconcile stable dependencies and peers across examples, adapter and generated
   apps. Record retained pins and narrowly scoped peer exceptions with reasons.
5. Validate production and dev against the real Go server, generated TypeScript
   and JSDoc apps, and browser interactions. Keep fixture assertions independent
   of production helpers. Check that regressions fail when their fix is removed.
   Record failures, skips and coverage gaps honestly; inspect browser evidence.
6. Update this journal and the README status when the release is adopted. Recheck
   combinations with separately pending fixes before integration. A later main
   merge or publication requires updating the status, not assuming it happened.

This is a manual maintenance procedure; it creates no scheduled task.

## 3.5.2 — reviewed 2026-12-13

Local candidate from 3.2.0. The [registry](https://registry.npmjs.org/@sveltejs%2fkit)
published [3.5.2](https://github.com/sveltejs/kit/releases/tag/%40sveltejs%2Fkit%403.5.2)
on December 8 at 15:13 UTC. Compared the 3.2.0 tarball with installed 3.5.2
and the [intervening releases](https://github.com/sveltejs/kit/releases).

- 3.2.1 hashes finite HTML bytes with MurmurHash3. Go preserves application tags
  and skips generation for no-store or nonce-bearing pages. Both generated
  binaries returned the tag computed independently by Kit over their HTTP body
  and 304 on revalidation. The example's nonce-bearing home page had no tag.
- 3.3.x changes to DevTools, build configuration and browser fetch handling
  come through Kit. Go loads use Go calls and have no Kit remote result cache
  to serialize. Kit owns the crawler, preloads, manifest generation and sync.
- 3.4.0 adds the remote file span attribute and method enforcement. The adapter
  opts out of Node preview. Method errors use status 405 in a 200 envelope. The scaffold's preview script runs the Go app.
- 3.4.1 applies origin checks to hyperlink pings and preserves Accept in Vary
  after application headers on negotiated responses. Go handler tests cover
  both. Remote requests reject malformed refresh metadata and form conversion
  bounds missing indexes across the finished submission. Binary forms count
  array slots before devalue expands them or invokes transport decoders.
  Kit's multi-parameter lookahead is translated for RE2, with the first
  separator checked against each capture. Go uses a producer per live request
  and does not
  share Kit's JavaScript iterator or nested query cache.
- 3.5.x brings streamed rejection handling to Kit's client and MIME detection
  to its dev server. Go observes a streamed rejection before hydration and
  passes the original rejection to the late consumer. A Goja test exercises
  that timing. Production and dev client handoff passed. Kit accepts TypeScript 6 or
  7.1+, so 6.0.3 remains the compatible stable version while latest is 7.0.2.

The unchanged stock queue still needs the declared-Inputs correction under its
exact 3.5.2 identity. Svelte 5.61.0, VitePlus 1.10.0 (core 8.4.2000),
pnpm 12.29.0 and Storybook 11.0.5 were exercised in TypeScript and JSDoc
scaffolds. Storybook 11 needs no VitePlus peer exception.

## 3.1.1 — reviewed 2026-11-02

skgo adopts stable Kit 3.1.1 from 3.1.0. Verified against the official npm
registry: `@sveltejs/kit@3.1.1` was published 2026-10-29T23:48:42Z and is the
`latest` tag; the previous pin 3.1.0 was published 2026-10-14. Reviewed the
[3.1.1 release](https://github.com/sveltejs/kit/releases/tag/%40sveltejs%2Fkit%403.1.1)
and compared the two registry tarballs file by file (19 files differ; peer
dependencies and `engines` are unchanged: svelte `^5.57.1`, vite `^8.0.12`,
typescript `^6.0.0`, Node `>=22.17`). Status: adopted on main in #449 and
published as skgo v0.46.0; the published channels and their consumer
verification are recorded at the end of this entry.

| Released change | SKGO disposition |
| --- | --- |
| A request whose own pathname is malformed but which `reroute` rewrites to a valid pathname answers 400 instead of throwing (`respond.js` now decodes `url.pathname` inside the same guard as the rerouted path). | Go answers 400 at the request boundary: `net/http` refuses an invalid percent escape before the handler runs, and the middleware's `decodePathname` rejects invalid UTF-8 in the pathname it routes, with or without a Go reroute (observed on the built example: `/rerouted/4%C02`, `/go-alias/page%C0` and `/go-alias/%C0` all 400). No change; `routing_path_test.go` covers the decoder and `example/reroute_test.go` the reroute path. |
| Function snapshots restored once on client-only startup; `//` pathnames are resolved with `url.origin` prefixed so route resolution cannot load another origin's code. | Inherited Kit browser client. Go rejects non-clean `//` request paths before dispatch (recorded at 3.0.0); no Go port. |
| Separate non-exported `query.batch` functions no longer share a batch (keyed by the function, not `__.id`). | Go batches are per request and per registered remote id; every Go batch query is a distinct declared registration, so no Go port. |
| Dev server reuses the original `fetch` across reloads (`instance.js` keeps the unwrapped fetch under `Symbol.for('sveltekit.unwrapped_fetch')`). | Inherited Kit development instance; `skgo dev` does not wrap `globalThis.fetch` (`fetch-bridge.js` dispatches explicitly). |
| Remote form submissions grouped in one pass (`group_formdata`) instead of `getAll` per field. | Go reads form entries once in order (`document_form.go`'s `readFormEntries`) and decodes the `formdata` wire once; no quadratic `getAll` exists in Go. |
| No file watcher while loading `src/env`; service-worker env injection keeps sourcemaps; `typescript.config` default is no longer a function; actionable errors for remote modules in server-only locations; `params.js` cannot pull server-only modules into the browser. | Inherited Kit Vite plugin, sync and config validation; Go owns none of these. |

The declared-Inputs queue source `src/core/postbuild/queue.js` is byte-identical
between 3.1.0 and 3.1.1 (stock SHA-256 `dbe8bbac…`, corrected `400bf345…`,
patch `0d35d370…`). The identical correction is packaged as
`kit-3.1.1-queue.{json,patch}` with correction ID
`skgo-kit-3.1.1-prerender-queue-v1`; the adapter, `kitpatch` and
`prerender.js` now derive those names from the single pin
(`toolchain.Kit` and the adapter's exact `@sveltejs/kit` peer) instead of
spelling the version.

This is the first Kit pin advance since `skgo kit-patch` shipped. On a project
created by v0.45.1, `kit-patch --apply` refused twice (installed Kit 3.1.0;
then skgo's own `@sveltejs/kit@3.1.0` patch entry as "conflicting"), so the
documented existing-project path could not advance a pin. `kit-patch --apply`
now leaves an installed earlier Kit to the required native install, replaces
skgo's earlier correction entry and deletes its patch file, and still refuses
foreign Kit patches; `--check` refuses while an earlier owned entry remains;
`skgo update` removes the orphaned owned patch file when it applies the stage.
Ownership is decided by bytes, not by name: an earlier entry is replaced only
when its file is a correction skgo shipped (or is already gone); an earlier
owned-name file the application edited makes `--apply` and `--check` refuse by
name and is left as written; an unreferenced `patches/skgo-kit-*-queue.patch`
is deleted only when it carries skgo's bytes; and the updater applies the same
test before removing a file absent from its stage. Every correction skgo has
shipped (3.0.0, 3.1.0, 3.1.1) is the same patch bytes, so the test is the
packaged patch digest; a pin whose patch bytes change must also recognise the
earlier digests or existing projects refuse to advance. Contracts:
`TestConfigureReplacesTheEarlierOwnedKitCorrection`,
`TestConfigureRefusesAnEditedEarlierOwnedKitCorrection`,
`TestVerifyRefusesWhileTheEarlierOwnedKitCorrectionRemains`, the
"foreign patch on an earlier Kit" refusal, and
`TestApplyFrontendRemovesTheEarlierOwnedKitPatch`.

Dependency refresh moves only Kit: 3.1.1's peers are satisfied by the retained
Svelte 5.57.2, svelte-check 4.7.7, VitePlus/core 1.3.0 and TypeScript 6.0.3.
Newer Svelte 5.57.3, svelte-check 4.7.8 and VitePlus 1.4.0 exist and are not
adopted here. Locks for `example/web` and `plugins/cli/example/web`, which
link the checkout adapter, were regenerated from installs; each changes only
the Kit entry (and Kit's resolved `magic-string` 1.4.3).
`plugins/native-shell/example/web` stays at published adapter 0.40.1 with Kit
3.1.0: that example deliberately pairs released skgo v0.41.0 with the published
adapter (its README; no local replace), the published adapter's exact peer and
`development()` gate require 3.1.0, and it advances through
`skgo update --complete-version` once a release carries the 3.1.1 adapter.
Verified on the restored pairing: released v0.41.0's `kit-patch --check` passes
with the Go workspace disabled, and the installed adapter's `development()`
accepts the installed Kit. `docs/index.html` still states 3.1.0; `docs/` is
edited only with permission, so that line is pending.

Local validation on this branch (macOS, Go 1.27.3, vp 1.3.0): `just test`
passed for every workspace module; `just build` of the example and
`svelte-check` (0 errors, 0 warnings) passed; the `skgo_qualification` example
suite including `TestBuiltClientHandoff` (Lightpanda) and
`TestCheckPassesOnTheUnmodifiedExample` passed; the gen/hotreload/adapter
process witnesses and the `skgo_dev_integration` real-session suite
(`TestRealSession*`, including client handoff) passed. Fresh creation: the real
`skgo new` from this checkout (`--adapter file:` packed adapter, `--sv-addon
file:internal/sv`, `--skgo-replace`) produced an app pinned to 3.1.1 with the
corrected queue installed; it built in production, served `/` with 200, and
`kit-patch --check` verified it. Edited application update: an app created by
main's v0.45.1 toolchain (Kit 3.1.0, earlier correction entry) received a Go
remote function and page, a page edit, README, static asset, script,
dependency and override edits; this checkout's `kit-patch --apply` replaced the
earlier correction, the native install moved it to 3.1.1 with the corrected
digest, `--check` verified, the app built and served `/`, `/notes` and the
static asset, and every authored file was byte-identical to its pre-update
snapshot while package.json and pnpm-workspace.yaml differed only in the
adapter, Kit pin and patch entry. Repeated from the same pre-update snapshot
after the byte-ownership change: with a line appended to the app's
`skgo-kit-3.1.0-queue.patch`, `--apply` refused by name and left the file,
manifest and workspace untouched; with the file restored the same path
advanced, built, and served `/`, `/notes` (authored heading) and
`/edited.txt` (authored body) with the five authored files byte-identical.
The registry and Go-proxy hops of `skgo update` need the published release
and are not exercised here.

### Published v0.46.0 — verified 2026-11-02

Main merged the adoption as #449 (`45e471a8`) and the Release published
v0.46.0. Artifact identities, read from the channels themselves:

- GitHub Release [v0.46.0](https://github.com/tylergannon/skgo/releases/tag/v0.46.0),
  published 2026-11-02T21:31:41Z; `skgo_0.46.0_darwin_arm64.tar.gz` sha256
  `a450fab3c9bc197c76afe237e84cf34ecbb0a5696d592f3889894a6c3ac70506`,
  `linux_amd64` `a16b679d…`, `linux_arm64` `a2b95ece…`; the extracted
  executable reports `skgo v0.46.0`, Go 1.27.3, and digests
  `4516e490fa2f10ea98488c21f04e4b0699eb19aaedfb1159aba195441a906c0b`.
- Go module `github.com/tylergannon/skgo@v0.46.0` on proxy.golang.org:
  `.info` time 2026-11-02T21:06:42Z, origin tag `refs/tags/v0.46.0` at
  `45e471a8e6e2677ffb8a6a49f4a680a78e7d4d21`, `go.sum`
  `h1:fZLpHssyE/ZBUCNWBbgyYkFc1axZP7EHZmukc9sx9lU=`.
- npm `@skgo/sveltekit-adapter@0.46.0` (`latest`), 2026-11-02T21:30:54Z,
  `sha512-agEgPkRSj/m9FUjns8cqcTXk0mrKEH4AbV1CGjUWfKYH+rdbGemZINSuppAf7t9BAc5rSUW7TPzOS9F1ovUxug==`,
  exact peer `@sveltejs/kit` 3.1.1; `@skgo/sv@0.46.0` (`latest`),
  2026-11-02T21:34:15Z,
  `sha512-JP77NiawsKABOsvhRrb2OJiL8m0plqOarFbOgCv3HzMdKfwpPRLJ3h8CjxN3oIojQtUdGAjKi+KEEAumJHbuVw==`,
  whose `sv-addon.js` is byte-identical to 0.45.1's.
- Homebrew cask `tylergannon/skgo/skgo` 0.46.0 (tap commit `b9ec1c5a`,
  2026-11-02T21:31:44Z) installs the Release tarball; the linked binary
  digests identically to the extracted executable above.

Consumer verification used only those artifacts (no checkout build, packed
adapter or local replace), with VitePlus 1.3.0, pnpm 12.14.0, Node 26.13.0,
Go 1.27.3 and the sv 1.2.0 that vp selects. Fresh creation: the published
v0.46.0 CLI's `skgo new` (minimal TypeScript, non-interactive) produced an
app pinned to adapter 0.46.0, Kit 3.1.1 and the 3.1.1 correction, with
`go.mod` requiring v0.46.0 and `go tool skgo` reporting v0.46.0; `just build`
and the standalone binary served `/` (200), `/_app/version.json` and a
rendered 404 page, and the scaffold's two Vitest tests, including the Chromium
component test, passed. Edited application update: the published v0.45.1 CLI
created an app (adapter 0.45.1, Kit 3.1.0, 3.1.0 correction) that then
received a Go `handle` middleware setting an `X-App45` response header, a Go
remote query with a `/notes` page, a home-page edit, `static/edited.txt`, a
README line, a package script, a `nanoid` devDependency and a workspace
override, all built and served before the update. The v0.45.1 executable's
`skgo update` downloaded the Release, replaced itself with v0.46.0 (digest
`4516e490…`), selected adapter 0.46.0 and sv add-on 0.46.0 from the registry,
upgraded `go.mod` to `v0.46.0`, replaced the 3.1.0 correction with the 3.1.1
entry and file, verified it installed, regenerated and ran `just build`. That
first run inherited this machine's `GOPRIVATE=github.com/tylergannon/*`,
which also sets `GONOPROXY`, so its module fetch was a direct Git fetch of
tag v0.46.0, not a proxy download (the scoped cache holds a `cache/vcs`
checkout). The update was therefore repeated from the archived pre-update
copy with a fresh v0.45.1 executable, an empty module cache and
`GOPROXY=https://proxy.golang.org` with no `direct` fallback,
`GONOPROXY=none`, `GOPRIVATE=none`, `GONOSUMDB=none` and
`GOSUMDB=sum.golang.org` (effective values captured at the top of its log):
it completed the same way, the cache holds no VCS checkout, only
`@v/v0.46.0.{info,mod,zip}` from the proxy and the
`sumdb/sum.golang.org/lookup/github.com/tylergannon/skgo@v0.46.0` record
carrying `h1:fZLpHssy…`, and its rebuilt binary served the same authored
behaviors below. After either run the six authored files were byte-identical
to their pre-update snapshot; package.json kept the
authored script and dependency while moving to adapter 0.46.0 and Kit 3.1.1
(the updater's own manifest writer also sorts keys, adds `packageManager` and
sets `devEngines.packageManager.onFail` to `error`, which a fresh scaffold
leaves at `download`); the workspace kept the authored override and gained
`vitest@*: 5.0.5`, the 3.1.1 patch entry and the adapter's release-age
exclusion; `go.mod` moved to v0.46.0 and Go 1.27.3. The rebuilt binary served
`/` with the authored heading, `/notes` with both Go-rendered notes,
`/edited.txt` and the `X-App45` header; in Chromium the home page hydrated
with no console errors or warnings and the `notes` link navigated client-side,
the client fetching `/_app/remote/o0aeqp/getNotes` (200) and rendering both
notes; the app's Vitest suite passed. Not established: `skgo check` on the
fresh app reports `svelte-format` failed because the scaffold ships no
Prettier, and on this machine `staticcheck` incomplete because the PATH
staticcheck (v0.8.1 built with go1.27.1) cannot read Go 1.27.3 export data;
neither involves Kit 3.1.1. When the two `skgo new` runs were started at the
same time, the v0.45.1 one failed in `sv add` with "Failed to download
community add-on packages … Unexpected end of input"; the published add-on
tarball is intact and the same command rerun alone succeeded, so the
concurrency is the observed circumstance, not an established cause. `docs/index.html` still states 3.1.0, and the native-shell example
keeps its released v0.41.0/adapter 0.40.1 pairing because its artifact targets
that core version.

## 3.1.0 — reviewed 2026-10-16

skgo adopted stable Kit 3.1.0 from 3.0.0 in #351. Publication and deployed
measurements remain separate. Reviewed the complete official releases for
[3.0.1](https://github.com/sveltejs/kit/releases/tag/%40sveltejs%2Fkit%403.0.1)
and [3.1.0](https://github.com/sveltejs/kit/releases/tag/%40sveltejs%2Fkit%403.1.0),
and compared their installed source.

| Released change | SKGO disposition |
| --- | --- |
| 3.0.1: generated relative type imports support NodeNext | Inherited Kit type generation. |
| CSP `report-sha256`, `report-sha384`, `report-sha512` | Go now quotes all three keywords in enforced and report-only policies. `TestCSPHashReportingKeywordsMatchKit31` uses literal output obtained from Kit 3.1's `Csp`; `TestProductionCSPHashReportingKeywords` exercises the production document handler. |
| `sveltekit.endpoint` span | Implemented with framework tracing; Go production mirrors Kit's operation, native development preserves Kit's existing span. See tracing handler and development integration contracts. |
| Project inside a `server` directory incorrectly classified server-only | Inherited Kit Vite import guard; no replacement Go module classifier. |
| Failed service-worker update no longer blocks deployment recovery | Inherited Kit browser client; no Go service-worker update implementation. |
| Prerender MIME inferred from generated physical files | Inherited adapter builder MIME map. Go's static handler independently pins `.html` and handles other extensions; existing `TestAPrerenderedPageIsServedFromItsFile` contracts cover HTML, data and XML artifacts. |
| Leave unchanged generated files alone | Inherited Kit sync compares physical bytes across processes. Go generation already compares formatted output before writes; `TestWriteFormatsGeneratedSourceBeforeComparing` verifies unchanged output retains its modification time. |
| Preserve parent focus for unfocused iframe startup/navigation | Inherited Kit browser focus implementation; no Go focus implementation. |
| Do not warn about Storybook `transformIndexHtml` plugins | Inherited Kit Vite plugin handling; the current generated Storybook is built in qualification. |

The declared-Inputs queue is unchanged from stock 3.0.0 and still closes too
early without SKGO's correction. The identical patch is requalified and packaged
for exact 3.1.0; stock/corrected digests and producer lifecycle controls remain
load-bearing. An unqualified Kit version continues to fail explicitly.

Dependency refresh selects Kit 3.1.0, Svelte 5.57.2, svelte-check 4.7.7,
VitePlus/core 1.3.0 (managed Vite 8.3.4, Vitest 5.0.5, Rolldown 1.2.14),
pnpm 12.14.0, Node LTS 24.22.0/types 24.19.2, Prettier 3.9.10/Svelte plugin
4.1.1, bits-ui 2.19.5, Playwright 1.64.1, sv 1.1.1/sv-utils 1.0.2/tsdown
0.23.1, and Storybook 10.6.2. TypeScript stays 6.0.3: latest stable 7.0.2
violates Kit's and svelte-check's peer contracts. Vite/Vitest remain VitePlus's
managed family. Go advances to 1.27.2, current Goja/Node compatibility packages,
Polytype 1.10.0 and current compatible dependencies. OpenTelemetry uses Go
1.47.0, Node API 1.9.1 and Node SDK 2.12.0. Node's current major is 26; the
supported application toolchain retains its LTS 24 line.

VitePlus 1.3 changed its executable launch path. The adapter's exact owner
recognition follows `bin/vite.js`, preserving outer-CLI signal cleanup; the
existing blocked-producer lifecycle test verifies this behavior.

Local dependency qualification: current example production build passed. Fresh
TypeScript minimal and JSDoc demo apps created by the real CLI both passed
production builds, Svelte check with zero diagnostics, Storybook 10.6.2 builds,
and their two Vitest tests including a Chromium component test. Queue,
newapp, update and addon suites passed. Full tracing/browser qualification is
recorded with the final integrated change; this entry does not certify every
upstream edge described above.

## 3.0.0 — reviewed 2026-10-03

**Adoption:** this change moves skgo's committed toolchain from next.28 to
released Kit 3.0.0, with main integration through
[PR #237](https://github.com/tylergannon/skgo/pull/237). Runtime qualification on
released base `bfea45a` is recorded below. This review does not claim full Kit
parity. At that adoption, the Release gate qualified both browser modes before npm
publication and tagging. Those historical runs do not qualify the replacement
development server.

**Consumer compatibility:** the adapter now requires stable Kit `^3.0.0`, the
addon requires sv `^1.0.1`, and new project creation requires VitePlus exactly
1.0.0. Existing prerelease/older-bootstrap consumers must upgrade those tools.
The Conventional Commit feature increment signals these changes as a pre-1.0
minor release (`v0.16.0`), rather than a patch or a premature 1.0 release.

**Verified release:** GitHub published `@sveltejs/kit@3.0.0` on
2026-10-01 at 17:21:04 UTC; npm published it at 17:22:34.593 UTC.
Sources: [official release](https://github.com/sveltejs/kit/releases/tag/%40sveltejs%2Fkit%403.0.0)
and [official registry](https://registry.npmjs.org/@sveltejs/kit).
The [stable source tarball](https://registry.npmjs.org/@sveltejs/kit/-/kit-3.0.0.tgz)
was compared with
[3.0.0-next.28](https://registry.npmjs.org/@sveltejs/kit/-/kit-3.0.0-next.28.tgz),
the actual prior pin. Registry timestamps, peer constraints and tarball integrity
are recorded in [registry.json](https://github.com/tylergannon/skgo/blob/4591dbaae678ff69f6edc4a705ecde3b3a63e58b/ephemeral/js-dependencies/registry.json).

**Baseline:** reviewed from PR235's published head, then reconciled onto released
main `bfea45a9dc5be011f9e4f37204f3b37eea350fde`, which includes the release repairs
and PR236 generator optimization. No separate pending change was cherry-picked.
The native private fields from performance fix `972ea684` remain intact.

### Changes and backend assessment

| Upstream change or reviewed contract | skgo impact and local decision | Evidence and limits |
| --- | --- | --- |
| Adding a trailing slash now prefixes relative redirects with `./`, so a colon in the final segment cannot be interpreted as a URL scheme (`src/utils/url.js`). | Updated `static.go` and `endpoint.go` to share this behavior, preserving query strings. | Real-handler regressions `TestAPrerenderedColonPathRedirectStaysOnTheSameOrigin` and `TestABasedRootRedirectCannotTurnAColonIntoAURLScheme` assert literal `./foo:bar/?q=1`, status and destination body. Both pass; an independent copy using the old behavior fails both. |
| Manifest wrapper still imports and calls `create_server(manifest)`; this wrapper is unchanged from next.28. | Fixed an existing adapter bug that stripped only the older `Server` constructor. Extract the manifest without evaluating Kit's server or invoking lazy nodes; reject unknown wrappers before evaluation. | `internal/adapter/manifest_test.go` uses a literal upstream-shaped wrapper, a server that throws if evaluated and a lazy node that must remain uncalled. Positive extraction and unknown/old-wrapper rejection pass; independent server-execution mutation fails. This is a prior bug uncovered by the release review, not a new 3.0.0 delta. |
| Diagnostics moved to `src/messages`; error names, text, links and sometimes identity changed. | Updated the two independent literal CORS error expectations in `example/universal_fetch_test.go` to released `load_fetch_cors` diagnostics. | Actual renderer/fetch contracts exercise missing and incorrect allow-origin headers. No claim that every diagnostic is unchanged. |
| `remote-functions.js`, `server/data/index.js`, `server/csrf.js` and `core/generate_manifest/index.js` are byte-identical to next.28. | No new Go wire migration identified in these files. Reserved `x-sveltekit-*` rejection and single-flight behavior already belong to the baseline. | Exact source comparison plus existing server/browser contracts; this statement covers these files, not all Kit server behavior. |
| Special self-origin asset, prerender, reroute and fallback fetches now use `redirect: 'manual'` to avoid an origin-spoofed network redirect. | Go serves the corresponding owned files/routes in process (`fetch.go`, `remote.go`), without Kit's network fallback. No equivalent Go redirect-following code was identified there. Generic external HTTP redirect behavior is retained. | Source ownership review and existing fetch destination/credential contracts. No adversarial redirect-sink-count test was added, so that security property is not claimed as proved. |
| Action-result locations starting `//` are prefixed with `/.`. | No Go port: skgo rejects non-clean double-slash request paths before action dispatch. Its supported path policy differs from this upstream edge case. | Source inspection; double-slash action parity remains unsupported/unproved. |
| CSP SHA-256 moved to awaited WebCrypto; prerender cache-control attributes are escaped. | Go computes dynamic CSP using native SHA-256; Kit's build owns prerender output. No Go API change was identified. | Existing `csp_test.go` checks independent literal hashes, nonces and directives; production build exercises normal prerendering. Hostile quotes/ampersands in prerender cache-control were not tested. |
| Cookie option handling became optional-safe. | Go uses typed cookie options and has no equivalent destructuring of an undefined JavaScript object. No migration identified. | Source/type review and existing cookie contracts, not exhaustive option equivalence. |
| Matcher validation moved; directory traversal now uses dirents with a symlink fallback. | Manifest/routing remains build-owned; no change identified for valid generated routes. | Generated apps and route suites exercise normal paths. Malformed parameter and symlink edge cases were not qualified. |
| Client navigation focus/scroll, bfcache, same-location origin comparison, keyed remote-form cleanup and prerender-resource finalization changed. | Inherited upstream browser code. No Go port identified. Dev browser qualification exposed hydration readiness and remote-form completion races: critical clicks now wait for an actual Svelte delegated handler; the example remote form disables submission while pending. | Tests retain single clicks and literal operation counts. Shared-form receipt checks wait for the real pending state to finish before reusing inputs. Normal navigation/forms are exercised; bfcache/focus/finalization edge cases are unproved. |

### Dependency selection

Inventory covers the package manifests and pnpm locks of `example/web`,
`internal/adapter`, and `internal/sv`; the adapter has peer declarations and no
standalone lock. Generator/advice pins, CI and package-manager configuration
were checked too. Locks were regenerated from
clean installations rather than keeping stale transitive selections.

| Package/family | Selected stable version | Retained constraint or migration |
| --- | --- | --- |
| SvelteKit / adapter peer | `3.0.0` / `^3.0.0` | Replaces `3.0.0-next.28`; installed source is the authoritative adapter reference. |
| Svelte; Vite plugin; svelte-check | `5.57.1`; `7.3.1`; `4.7.6` | Current verified stable versions. |
| VitePlus / aliased Vite core | `1.0.0` / `1.0.0` | Exports Vite `8.3.1` and Rolldown `1.2.11`. Standalone latest `8.3.2` / `1.2.12` are not substituted into the managed runtime: module identity matters to Kit's SSR environment. Exact alias override avoids duplicate Vite cores. |
| Managed Vitest / browser-playwright family | `5.0.1` | Standalone latest is `5.0.3`; generated direct Vitest/browser packages follow VitePlus's bundled family to keep compatible shared instances. |
| vitest-browser-svelte | `3.1.0` | Stable sv emits `2.1.1`, whose peer requires Vitest 4. Version 3.1.0 supports managed Vitest 5 and passed real Chromium tests. |
| TypeScript | `6.0.3` | Retained despite stable `7.0.2`: Kit requires `^6.0.0`, and svelte-check accepts only 5/6. |
| Node types | `24.19.1` | Updated within 24.x to match pinned Node `24.21.0`; latest `26.6.4` describes another runtime major. |
| Playwright; yaml | `1.63.0`; `2.9.1` | Current verified stable versions retained. Playwright is now `playwright-core` `1.64.1`, a dev dependency of `example/web` whose client handoff check drives Lightpanda `1.0.1` over CDP. |
| sv; sv-utils; tsdown | `1.0.1`; `1.0.0`; `0.23.0` | Stable-only generator selection replaces prerelease selection; adapt `pnpm.allowBuilds` to `{ cwd, packages }`. Rebuilt the distributed addon. tsdown's separate lock resolves Rolldown `1.2.12`. |
| Storybook / create-storybook / SvelteKit integration | `10.6.1` | Upgrade matching packages together. Storybook's optional VitePlus peer range is stale; permit only `storybook@10.6.1>vite-plus: 1.0.0` after an actual Storybook build passes. |
| Extra generated-template packages | `@storybook/addon-svelte-csf 5.1.5`; `@sveltejs/enhanced-img 1.0.0`; `playwright 1.63.0` | Actual generated installations match verified stable registry versions. Upstream sv ranges resolve these versions; no additional pin was needed. |
| pnpm | `12.9.1` | Released after initial qualification; official registry/release verified on 2026-10-04. Update example/tooling/CI pins together. The aliased Vite package's own version is 1.0.0, so its narrow peer exception records that version, not exported Vite 8.3.1. |

Sources for each selection are the official registry URLs and metadata in
`registry.json`; managed tool versions were verified in installed packages and
against the [VitePlus 1.0.0 release](https://github.com/voidzero-dev/vite-plus/releases/tag/v1.0.0).
The peer exceptions are explicit compatibility decisions, not upstream range
satisfaction. Future version changes require reviewing or removing them. `skgo new` requires
bootstrap VitePlus exactly 1.0.0, and the addon refuses any other installed
VitePlus version. This deliberately prevents an older global executable from
silently generating its older managed family or a newer unqualified combination;
the README names the required version. Plain Vite projects have no VitePlus
version prerequisite. VitePlus itself emits broader wildcard Vite peer rules in
generated projects; those upstream rules are retained there. The example's own
alias exception is exact. A successful peer check includes those explicit
exceptions and is not a claim that upstream semver ranges accept the aliases.

### Local validation on the combined released-main base

All browser runs used two workers and Go runs used `GOMAXPROCS=2` and
`GOFLAGS=-p=2`. Dev source-edit scenarios completed before the final production
build so restored files could not invalidate the frontend freshness check.

- Main-example browser suite: **174 dev scenarios and 174 production scenarios
  passed**, with no skips, on the combined `bfea45a` base. Production ran against
  a task-owned Go binary with Node excluded from its runtime PATH. Its logs
  were local and are not in the repository.
- Fresh production build, `just test` for both modules, `just vet`, and example
  type checking passed. The Go suite includes literal handler contracts,
  startup of the production SSR runtime, 500-document renderer retention with
  native private fields and frontend build freshness. Type checking reported
  zero errors and warnings. The only platform-conditional skip is Windows-only
  and was not applicable on this macOS host. Logs: `local-final-prod-build-fresh.log`,
  `local-final-go-test.log`, `local-final-vet.log`, `final-svelte-check.log`.
- Real CLI-created TypeScript minimal and JSDoc demo projects using VitePlus
  1.0.0 were regenerated with the merged Go generator, production-built and
  type-checked (zero errors and warnings); each passed two unit/Chromium tests
  with no skips. The **same JSDoc app** also passed its Storybook build and
  `pnpm peers check` with the narrow exact peer exception. Logs:
  `final-generated-ts-*` and `final-generated-jsdoc-*`.
- After adding the bootstrap prerequisite, the real CLI rejected installed
  global VitePlus 0.3.3 before it created an app, and fresh VitePlus 1.0.0
  TypeScript and JSDoc app creation succeeded. Literal Go fixtures also reject
  prerelease, newer patch and newer major versions before creation; an
  independent mutation without the prerequisite fails those regressions. Both
  post-fix fresh apps also passed type checks (zero errors/warnings), two
  unit/Chromium tests each and clean peer checks. Logs: `local-old-vp-rejection.log`,
  `local-qualified-ts-*`, `local-qualified-jsdoc-*` and
  `local-bootstrap-independent-*`.
- An independent temporary production mutation lowering native private fields
  failed the fixed 33,554,432-byte retention ceiling (72,350,880 bytes retained,
  versus 6,444,872 in the native candidate). Manifest extraction and redirect
  regressions also fail independent mutations. This negative proof was run
  before released-main reconciliation; the performance code and tests are
  unchanged from that candidate and released main, and the final full suite
  rechecks retention.
- Fresh Chromium inspection of the final local production build exercised a
  sign-in command and enhanced remote form with a distinctive literal input.
  It verified Go's resulting session and receipt, re-enabled submission and no
  page errors. Home and Actions screenshots were captured and inspected;
  capture details are in `local-final-browser-inspection.log` (2026-10-03
  15:17:34–15:17:36 UTC). The images are
  `ephemeral/screenshots/stable-js-final-local-home.png` and
  `stable-js-final-local-actions.png`; they visibly show the literal input
  `Tyler final local 2026-10-03`, distinct from earlier captures.

The working-tree code checked above was committed as `5d3e1a0`. The independent
[whole-change review](https://github.com/tylergannon/skgo/blob/4591dbaae678ff69f6edc4a705ecde3b3a63e58b/ephemeral/reviews/20261003-stable-js-main-round-03.md)
ran `just test` again at that committed head (21 packages passed), verified the
addon distribution against a fresh build, and inspected both screenshots. Its
outcome was **only nitpicks remain**. No Go or browser implementation changed after those runs; later edits clarify
the installation command and this record, and update the package manager as
described below. Committing already checked content alone does not require
repeating the checks.

An old global VitePlus bootstrap, stale CORS expectations, an existing manifest
extraction bug, browser readiness/form-completion races and stale build inputs
were found and resolved; no known failing contract was waived. The manual
inspection initially used an incorrect bundle path and guessed a remote input's
HTML name; the corrected run used the actual artifact and accessible control.
The readiness fixture intentionally depends on pinned Svelte's delegated event
symbol; a future event implementation change requires reviewing that fixture.
Dev form readiness uses a handler in the same component and is not a general
form-readiness API. Executor
interruptions delayed local qualification but are not passing evidence.

Remaining coverage limits are listed per contract above. The published version
and merged commit are determined by the existing
[Release gate](https://github.com/tylergannon/skgo/actions/workflows/release.yml);
it qualifies and tags the exact main SHA, without a separate manual tag or
publication path.

The 2026-10-04 registry recheck found only pnpm had advanced since this review
(to 12.9.1). Its [official release](https://github.com/pnpm/pnpm/releases/tag/v12.9.1)
is stable and fixes frozen catalog-peer installs, trust checks and lifecycle
handling. All three frozen installs with 12.9.1 passed; only the lockfiles' package-manager
documents changed, and the application dependency graphs remained byte-identical.
Exact-head CI and the normal release gates will qualify this update; previous
runtime evidence covers unchanged application code.

The from-scratch [CI run on `4dbcc11`](https://github.com/tylergannon/skgo/actions/runs/37167486860)
passed install, build, vet and all Go tests with pnpm 12.9.1. The local frozen
installs above were up-to-date checks, not clean relinks; CI is the clean-install
evidence. Review caught the local embedded build predating the refreshed
manager lockfile. A local `pnpm run build` attempt then failed because the
example script named `vite`, while the managed installation exposes `vp`.
The package's `build` and `dev` entries now invoke the installed `vp` built-ins.
The canonical `ORIGIN=http://127.0.0.1:18018 just build` completed and refreshed
`build/`, including `build/skgo.manifest.json` and `build/ssr/bundle.js`, so Go's
embedded frontend freshness is current. Direct project-local `vp dev` also
started on `127.0.0.1:51731`; its read-only `@vite/client` response identified
VitePlus core 1.0.0. Final local `just test` passed in captured tool output;
the saved final dev/Go log files contain the earlier restricted-socket failures,
not those successful retries. The exact-head [CI run on `f572a58`](https://github.com/tylergannon/skgo/actions/runs/37168579712)
passed install, canonical build, vet and all 21 Go test packages; it is the saved
final Go/build evidence. Final PR-head CI remains the merge gate, and the
merged-head browser gates remain the release gate.
Release receipts are the workflow, npm versions and annotated Go tag.

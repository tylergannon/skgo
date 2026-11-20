# Dependency upkeep review — 2026-11-19 round 02

Review target: the current implementation in worktree
`/Users/tyler/.codex/worktrees/dependency-upkeep-20261116/skgo`, branch
`codex/dependency-upkeep-20261116`, at commit `44e2f60d` (`chore: adopt
SvelteKit 3.4.0`). It sits on `43fc5910` and `7a2ddb77` (both `chore: refresh Go
dependencies`), which sit on `origin/main` `ddfcc5a8`. The tracked tree is clean.
Untracked: the round-01 review, an empty round-02 runner log, and the new
worklog `ephemeral/worklog/202611190900-dependency-upkeep.md`.

Authoritative sources: the `keep-skgo-dependencies-current` automation prompt
(`~/.codex/automations/keep-skgo-dependencies-current/automation.toml`) and its
`memory.md`, `CLAUDE.md`, the `agent-protocol` skill,
`ephemeral/sveltekit-current/SKILL.md`, `SVELTEKIT_COMPATIBILITY.md`, the three
upkeep worklogs, and round 01
(`ephemeral/reviews/202611180820-dependency-upkeep-round-01.md`).

## Evidence inspected

- `git show` of all three branch commits. I read the full Kit 3.4.0 diff
  (everything except the lockfiles).
- The official registry tarballs `@sveltejs/kit@3.2.0` and `@3.4.0`, compared
  file by file (`diff -r`). I read the full diffs of `runtime/server/respond.js`,
  `remote-functions.js`, `page/render.js`, `page/load_data.js`, `state.js`,
  `app/server/remote/shared.js`, `utils/routing.js`, `app/paths/*`,
  `postbuild/crawl.js`, `utils/fork.js`, `default-error.html` and
  `types/internal.d.ts`. I also confirmed that the installed
  `example/web/node_modules/@sveltejs/kit` is 3.4.0 and contains the new
  `render.js` code.
- The Go code these changes touch: `document.go` (`write`, `stream`),
  `loadevent.go` (`SetHeader`, `applyTo`), `remote.go` (`Intercept`,
  `ServeHTTP`, `servePrerender`, `serveQuery`, `serveCommand`), `remote_batch.go`,
  `remote_form.go`, `remote_live.go`, and `internal/kithash`. I also read the
  example contract tests `example/ssr_test.go` and `example/middleware_test.go`.
- `plugins/native-shell/example/README.md`, its `web/package.json` and
  `pnpm-workspace.yaml`, and the installed published adapter's
  `skgo-adapter/dev.js` and `prerender.js`.
- `internal/update/frontend.go` (the release-age exception guard) and
  `internal/toolchain/pins.go`.
- Live npm registry `latest` and publication times (2026-11-19, about 15:40Z).

Checks run on `44e2f60d` (all passed, and the tracked tree stayed unchanged):

- `just test`
- `just vet`
- `GOWORK=off go mod tidy -diff` in all eight modules
- `GOWORK=off go build ./...` in all eight modules: seven pass. The
  `plugins/native-shell/example` failure is pre-existing (see Observations).
- `vp install --frozen-lockfile` in `example/web`, `plugins/cli/example/web`,
  `plugins/native-shell/example/web` and `internal/sv`
- `vp run check` in `example/web` (1280 files) and `plugins/cli/example/web`
  (344 files): 0 errors and 0 warnings in each.
- `go test -count=1 -tags skgo_qualification ./example -run
  'TestBuiltClientHandoff|TestMiddlewareTransforms|TestARenderedPageDoesNotRepeatItself'`
  against the built example, with Lightpanda.

Reproductions (findings 2 and 3):

- A probe test in a `git archive 44e2f60d` copy under the scratchpad, not in
  this worktree.
- The published adapter's `development()` gate, run under
  `plugins/native-shell/example/web`.

Not run:

- A real `skgo new` from this checkout.
- An upgrade of an existing application (finding 4).
- `vp run build` (I used the existing `example/web/build`, written 09:27 at
  commit time).
- `skgo_dev_integration`.

## Round-01 dispositions

| Round-01 finding | Status at `44e2f60d` |
| --- | --- |
| 1. Raised plugin `skgo` requirement broke isolated `plugins/cli/example` | **Fixed.** Plugin requirements are back at `v0.41.0`/`v0.43.0`. All eight modules are tidy with `GOWORK=off`. `plugins/cli/example` builds. |
| 2. Frontend line not current against live npm | **Partly fixed.** Kit 3.4.0 and Svelte 5.58.0 are adopted. VitePlus 1.7.0 and Vitest 5.1.1 are neither adopted nor recorded (finding 5). |
| 3. Recorded proof named a different commit than the implementation | **Resolved for what was claimed.** I re-ran the claimed checks on the committed `44e2f60d` and they pass. The remaining gaps are in scope, not in the commit (findings 1, 2 and 4). |
| 4. `x/tools` moved without sibling pins | **Fixed.** `Justfile:55` installs `goimports@v0.53.0`, and `plugins/native-shell/example/go.mod:39` is `v0.53.0`. |
| 5. Unrecorded test change | **Fixed.** Recorded as a `correction` in `ephemeral/worklog/202611161115-dependency-upkeep.md`. |

## Findings

### 1. Issue — verifiable divergence: Kit 3.4 changed the document ETag rules, and Go and its contracts still follow Kit 3.2

The request is to "preserve the existing product design and behavior". The
product's design is that "Kit is the spec" and "a mirrored feature obeys kit's
constraints" (`CLAUDE.md`). In production, Go writes the rendered document's
response headers itself (`document.go:1077-1110`). That code mirrors Kit's
`render_response`.

Between 3.2.0 and 3.4.0, Kit rewrote how it sets the document ETag. The
installed code is at `example/web/node_modules/@sveltejs/kit/src/runtime/server/page/render.js:614-650`.
The changes:

- **Hash.** The ETag is now a MurmurHash3 of the UTF-8 response bytes
  (`hash_bytes.js`, a new file). It used to be the djb2 string `hash(transformed)`.
- **Skipped when `setHeaders` set an `etag`.** The comment reads "an `etag`
  from `setHeaders` replaces ours".
- **Skipped when `cache-control` contains `no-store`.** The comment reads "a
  `no-store` response is never revalidated".
- **Skipped on any page whose markup contains the CSP nonce.** The comment reads
  "a page with a nonce can never generate matching etags".
- **`content-length` is now set explicitly.**
- **`; nopush` is dropped from Link preload headers.** Go emits no Link headers,
  so this one does not apply.

To support the `setHeaders` checks, 3.4 moved `setHeaders` storage into
`state.headers` (`respond.js`, `state.js`).

Go still applies 3.2's rule unconditionally:

- `document.go:1081` computes `"` + kithash.Kit(document) + `"` (djb2) for every
  non-streamed document.
- `document.go:1083-1096` applies the load's `SetHeader` values and then
  overwrites `ETag` with that hash.
- `document.go:1100` answers 304 against that ETag.

So on 3.4.0:

- **CSP nonce pages.** On every nonce-mode page (the whole built example), Go
  sends an `ETag` where Kit 3.4 sends none. I confirmed this on the built
  example: `TestMiddlewareTransformsOnlyTheMiddlewarePagesDocumentsAndNothingElse`
  passes, and it asserts `ETag == "\"" + kithash.Kit(body) + "\""` on a nonce
  page (`example/middleware_test.go:103-107`).
- **A load that calls `SetHeader("etag", …)`.** Go replaces the application's
  ETag with its own and revalidates against its own. Kit (3.2 and 3.4 alike)
  keeps the application's value. Kit 3.4 now states that rule in the renderer.
- **A load that sets `cache-control: no-store`.** Go still emits an ETag and
  can still answer 304. Kit 3.4 does neither.

The contract tests now cite Kit source that no longer exists in the pinned
package. `example/ssr_test.go:198-211` justifies the per-render ETag on nonce
pages by "`render.js:636`, `headers.set('etag', hash(transformed))`", and states
that such a page "is *supposed* to get a fresh ETag every render". Kit 3.4
removes exactly that. Because these are `skgo_qualification` tests, they keep
passing and cannot see the drift.

Development and production now also diverge, though I did not observe this
directly. `skgo dev` uses native Kit SSR, and no Go or adapter development code
touches `etag`. So development serves Kit 3.4's ETag rules, and production
serves Go's 3.2 mirror.

None of this is recorded. The candidate's "Verified 3.4.0 changes" paragraph
(`ephemeral/sveltekit-current/SKILL.md:97-101`) and its worklog omit the ETag
rewrite entirely. The worklog's single compatibility claim covers only the queue
hash and the remote method checks.

Expected disposition, per the journal procedure (`SVELTEKIT_COMPATIBILITY.md`
step 3): port the 3.4 rule into `SSR.write`, with literal-fixture contracts and
the stale `render.js:636` rationale corrected. The rule is:

- skip the ETag when `SetHeader` set `etag`, when `cache-control` contains
  `no-store`, or when the document contains the request's nonce;
- hash the bytes the way `hash_bytes` does, if Go's ETag should match Kit's
  value byte for byte.

Alternatively, record a source-backed reason to keep Go's rule. One part of
the gap is pre-existing: Go also overwrote a `SetHeader` ETag under 3.2. The
nonce and `no-store` skips, and the hash change, are new in this range.

### 2. Issue — verifiable bug: two Kit 3.4 remote-function changes the record says Go already handles are not handled

The worklog says: "Its newly enforced remote methods match SKGO's existing
routed methods". `SKILL.md:97-99` lists "remote-call spans include the source
file; all remote function kinds enforce their HTTP method" as verified 3.4.0
changes. Both are only partly true.

**Method enforcement, `prerender` in development.** Kit 3.4 adds
`check_method(event, 'prerender', 'GET')`
(`node_modules/@sveltejs/kit/src/runtime/server/remote-functions.js:323`). Go's
other kinds already match:

- `serveQuery`, `serveLive`: GET
- `serveBatch`, `serveForm`, `serveCommand`: POST

But Go's development prerender handler, `servePrerender` (`remote.go:797-816`),
has no method check. In production, `Intercept` and `ServeHTTP` send a non-GET
prerender call to a 404, so only development is affected. Reproduction: a probe
test in an archived copy of `44e2f60d`. It used `testRemotes(t,
RemoteConfig{Development: true}, prerenderFn)` and
`Intercept(http.NotFoundHandler())`, the same set-up as
`TestDevelopmentPrerenderHTTPPreservesErrorsAndRedirects`.

```
POST   -> status 200, Go calls 1, body {"type":"result","data":"[{\"_\":1,\"p\":2},\"ok\",…]"}
PUT    -> status 200, Go calls 1, …
DELETE -> status 200, Go calls 1, …
```

Kit 3.4 answers these with 405 and "`prerender` functions must be invoked via GET
request, not POST". The fix belongs beside the other five checks, in the same
message shape, with a contract next to the existing development-prerender tests.

**Span attribute.** Kit 3.4 adds `'sveltekit.remote.call.file': internals.file`
to the remote-call span (`remote-functions.js:226`). Go mirrors that span with
`sveltekit.remote.call.type` and `.name` only (`remote.go:761`, asserted at
`tracing_test.go:196-198`). `Remote` already carries the module path
(`remote.go:242`, `module`), the same root-relative path Kit's `__.file`
receives, so the mirror needs no new input. Once the record says "verified",
leaving it out is a gap in a mirrored feature, not something Go inherits from
Kit.

### 3. Issue — the native-shell release example is hand-edited into a pairing no release ships, and its published adapter rejects it

`plugins/native-shell/example/README.md:3-33` defines this as the release
example. It pairs released skgo with the published adapter, and it advances
only through `skgo update --complete-version VERSION`: "no source editing or
adapter-version guessing is required". The 3.1.1 journal entry
(`SVELTEKIT_COMPATIBILITY.md`, "`plugins/native-shell/example/web` stays at
published adapter…") states the same rule: the published adapter's exact peer
and `development()` gate require its own Kit.

`44e2f60d` edits `plugins/native-shell/example/web/package.json` by hand:

- Kit `3.2.0` → `3.4.0` and Svelte `5.57.3` → `5.58.0`
- the adapter stays at published `@skgo/sveltekit-adapter@0.46.0`, whose exact
  peer is `@sveltejs/kit: 3.1.1` and which ships only `compat/kit-3.1.1-queue.*`

It also adds `@sveltejs/kit@3.4.0` to that example's
`minimumReleaseAgeExclude`. Meanwhile:

- `go.mod` still requires released `skgo v0.41.0` (a third release line);
- the workspace still excludes `@skgo/sveltekit-adapter@0.40.1`, a version it no
  longer installs.

Reproduction, the installed adapter's own gate:

```
$ cd plugins/native-shell/example/web
$ SKGO_DEV_DIR=… SKGO_DEV_ORIGIN=http://127.0.0.1:1 vp exec node --input-type=module \
    -e "…(await import('./node_modules/@skgo/sveltekit-adapter/skgo-adapter/dev.js')).development({config:{paths:{}}})…"
REJECTED: skgo development requires @sveltejs/kit@3.1.1, installed 3.4.0.
```

The published adapter's `prerender.js` `verifyKitQueue` would refuse in the
same way: it reads metadata for 3.1.1 and compares it with installed 3.4.0.
That happens as soon as this example declares prerender `Inputs`.

This defect is not new. #454 introduced the same unreleased pairing at Kit 3.2.0
(`origin/main` has adapter `0.46.0` with Kit `3.2.0`, which the gate also
rejects). This candidate extends it rather than repairing it. The request
covers existing-consumer validation, and this example is the repository's
checked-in existing consumer.

The repair the README prescribes is `skgo update --complete-version` to a
released pairing. Otherwise, leave the example's frontend alone until a release
carries the 3.4.0 adapter. Either way, record which release pairing the example
represents.

### 4. Issue — incomplete requirement: no existing-consumer validation for a change of Kit correction identity

The request requires "generated-consumer and existing-consumer validation". This
candidate changes the identity of the owned Kit correction that every existing
application carries:

- `skgo-kit-3.2.0-queue.patch` → `skgo-kit-3.4.0-queue.patch`
- correction ID `skgo-kit-3.4.0-prerender-queue-v1`

An existing application advances only through `kit-patch --apply`,
replacement of the owned entry, a native install and `skgo update`. The
replacement works by byte ownership, and the patch bytes are unchanged
(`0d35d370…`).

The worklog's proof covers the checked-in examples:

- frozen installs
- "generated-consumer checks/builds" (the two `vp run check` runs)
- `just test`, `just vet`, the isolated tidy diffs, and the built handoff

It records no `skgo new` from this checkout and no upgrade of an application
created by released v0.46.3 (Kit 3.2.0 correction). The 3.1.1 adoption did
both:

- fresh creation with the packed adapter, `--sv-addon file:` and
  `--skgo-replace`;
- an edited v0.45.1 application advanced through `kit-patch --apply`, then
  `--check`, a build, and serving the authored routes byte-identically.

The unit contracts `TestConfigureReplacesTheEarlierOwnedKitCorrection` and
`TestApplyFrontendRemovesTheEarlierOwnedKitPatch` use 3.1.0 as the earlier
version and literal fixtures. They do not exercise a real 3.2.0-era application.

The candidate also persisted a fresh `@sveltejs/kit@3.4.0` release-age
exclusion in two examples. `internal/update/frontend.go:183-240` accepts only an
adapter exclusion during an update and refuses any other authored change to
`pnpm-workspace.yaml`. A real existing-application update inside the
release-age window is therefore the case to observe, not assume.

### 5. Issue — incomplete requirement: VitePlus 1.7.0 and Vitest 5.1.1 are neither adopted nor recorded

Live registry `latest` at review time:

| Package | Pinned | npm `latest` | Published |
| --- | --- | --- | --- |
| `@sveltejs/kit` | 3.4.0 | 3.4.0 | 2026-11-18 22:50Z |
| `svelte` | 5.58.0 | 5.58.0 | 2026-11-18 06:56Z |
| `vite-plus` | 1.6.0 (`internal/toolchain/pins.go:30`) | 1.7.0 | 2026-11-17 03:34Z |
| `@voidzero-dev/vite-plus-core` | 1.6.0 | 8.3.8000 | 2026-11-17 03:28Z |
| `vitest` | bundled 5.1.0 (native-shell override 5.0.5) | 5.1.1 | 2026-11-18 07:35Z |

Kit 3.4.0's peers (vite `^8.0.12`, svelte `^5.57.1`, typescript `^6.0.0`) are
satisfied, and the worklog's TypeScript 7 exclusion is source-backed.

The 2026-11-18 worklog entry names VitePlus 1.7.0 and Vitest 5.1.1 as part of
the stale frontend line. The 2026-11-19 decision silently drops them. It says
"advance the separate frontend compatibility lane to live npm Kit 3.4.0" and
says nothing about VitePlus. VitePlus 1.7.0 is not routine either:

- it depends on `vite: npm:@voidzero-dev/vite-plus-core@8.3.8000`, so core is
  now versioned on Vite's line;
- every example and generated application pins
  `"vite": "npm:@voidzero-dev/vite-plus-core@1.6.0"`, plus a matching override
  and peer rule.

That is a compatibility decision the lane should either carry or record as
deliberately deferred, with its reason. As things stand, a release from this
candidate would again be stale under the automation's own freshness contract,
with nothing recording why.

### 6. Nitpick — the candidate's record is not checkpointed, and the compatibility journal is not updated

- `ephemeral/worklog/202611190900-dependency-upkeep.md` and the round-01 review
  are untracked. `44e2f60d` touches no worklog. Both earlier branch commits
  carried their worklog entries. `agent-protocol` item 4 asks for the worklog
  append in the checkpoint commit. As it stands, the decision that moved the
  lane from 3.3.1 to 3.4.0 exists only in an untracked file.
- `SVELTEKIT_COMPATIBILITY.md` stops at 3.1.1, though its procedure (steps 3 and
  6) says to update it on adoption. 3.2.0 skipped it too, so the gap is
  pre-existing. The candidate's only compatibility record is the
  three-sentence `SKILL.md` addition, which is where findings 1 and 2 went
  unrecorded.

## Observations that are not findings against this candidate

- Kit 3.3's "remote values awaited inside a server load stay out of the
  serialized page" (`load_data.js`, `shared.js`, `is_in_server_load`) needs no
  Go port. Go records remote answers only for calls made during the Goja render
  (`document.go:995-1006`). Go server loads call Go code directly and never go
  through that recording.
- These changes belong to Kit's browser client or build tooling, and Go mirrors
  none of them:
  - `resolve_route` suffix and params handling (`utils/routing.js`, `app/paths/*`)
  - the crawler's attribute-quote fix (`postbuild/crawl.js`)
  - `FORCE_COLOR` in the fork (`utils/fork.js`)
  - the default error page's whitespace
  - the DevTools dock
  - `vite.customPreview`
- The queue source is byte-identical. The stock SHA-256 `dbe8bbac…` matches the
  3.4.0 tarball, so the bounded correction carries over unchanged. The lockfiles
  record `patch_hash=0d35d370…`.
- `plugins/native-shell/example` still fails `GOWORK=off go build`
  (`skgo.HookValues` arity against released v0.41.0), exactly as on `origin/main`.
- Go 1.27.4 and the direct Go dependencies remain current, per round 01 and the
  candidate's `43fc5910` refresh. I did not re-query `go.dev/dl` this round.

## Outcome

material findings remain

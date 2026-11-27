# Dependency upkeep review — 2026-11-25 round 03

Review target: the VitePlus 1.8.0 adoption in worktree
`/Users/tyler/.codex/worktrees/dependency-upkeep-20261116/skgo`, branch
`codex/dependency-upkeep-20261116`.

The target moved while I was reviewing it. When I started, it was uncommitted
changes to 15 files on top of `06e437a3` (`chore: record VitePlus 1.8 upkeep
boundary`). At 05:24 -0600 those changes were committed as `e0fa2379` (`chore:
adopt VitePlus 1.8 toolchain`). That commit contains the same 15 files with
the same line counts, plus four lines appended to
`ephemeral/worklog/202611241015-dependency-upkeep.md`. The tracked tree is now
clean. During the same window, the empty untracked
`ephemeral/reviews/202611251020-dependency-upkeep-round-03.runner.log`
disappeared from the worktree. It was not committed. All findings below are
against `e0fa2379`.

The branch is `origin/main` `ddfcc5a8` plus eight commits:

- two Go refreshes (`7a2ddb77`, `43fc5910`)
- Kit 3.4.0 (`44e2f60d`) and its review repairs (`57fe2446`)
- the native-shell pairing restore (`e27a50a9`)
- VitePlus 1.7 (`75141ba9`)
- the 1.8 boundary record (`06e437a3`) and VitePlus 1.8 (`e0fa2379`)

The branch has no upstream.

Sources I used as authoritative:

- `CLAUDE.md`
- `ephemeral/guide-pages/SKILL.md`
- `ephemeral/sveltekit-current/SKILL.md`
- `SVELTEKIT_COMPATIBILITY.md`
- the six `ephemeral/worklog/*dependency-upkeep*.md` entries
- round 02 (`ephemeral/reviews/202611190945-dependency-upkeep-round-02.md`)

The `agent-protocol` skill and the upkeep automation prompt are not available
in this session, so I did not consult them.

## Evidence inspected

- The full non-lockfile diff of `e0fa2379`, and the package-level changes in
  both lockfiles:
  - VitePlus 1.8.0 and core 8.3.8001
  - Vitest 5.1.1
  - `tsrs` 7.1.0-beta.tsrs4
  - transitive `ws`, `magic-string` and `tinybench`
- `git show` of `75141ba9`, to compare its adoption surface with this one, and
  of `57fe2446` for the middleware-test history.
- How the code consumes `toolchain.VitePlus` and `toolchain.VitePlusCore`:
  - `internal/update/alignment.go`, `complete.go` and `frontend.go`
  - `internal/newapp/environment.go`
  - `internal/sv/sv-addon.source.js`
  - `internal/toolchain/pins_test.go`
  - `cmd/skgo-native-release/main.go` (`freezeTools`)
- `.github/workflows/qualification.yml` and `release.yml` (the `setup-vp`
  step and the `mise` step), plus `example/mise.toml` and its history.
- Every tracked Markdown, HTML and template file outside `ephemeral/` that
  states a VitePlus version.
- Live npm registry `latest` and publication times, queried about 11:25Z:

| Package | Pinned | npm `latest` | Published |
| --- | --- | --- | --- |
| `vite-plus` | 1.8.0 | 1.8.0 | 2026-11-24 03:17Z |
| `@voidzero-dev/vite-plus-core` | 8.3.8001 | 8.3.8001 | 2026-11-24 03:13Z |
| `vitest` (bundled by VitePlus 1.8.0) | 5.1.1 | 5.1.1 | 2026-11-18 07:35Z |
| `@sveltejs/kit` | 3.4.0 | 3.4.0 | 2026-11-18 22:50Z |
| `svelte` | 5.59.1 | 5.59.1 | 2026-11-20 19:07Z |
| `svelte-check` | 4.7.8 | 4.7.8 | 2026-11-01 |
| `typescript` | 6.0.3 | 7.0.2 (outside Kit's `^6.0.0` peer) | 2026-07-08 |
| `@types/node` | 26.6.6 | 26.6.10 | 2026-11-25 07:36Z, under four hours old |

The `vite-plus@1.8.0` manifest declares:

- `vite: npm:@voidzero-dev/vite-plus-core@8.3.8001`
- `vitest: 5.1.1`
- Node `^22.18.0 || ^24.11.0 || >=26.0.0`

Compared with 1.7.0, only the core, Vitest and `tsrs` versions differ. The
worklog's statement that VitePlus 1.8.0 "keeps the qualified Node range and
Vitest 5.1.1" is correct.

Checks run. All passed, and the tracked worktree was left unchanged.

- `just test` on the current tree. Afterwards I re-ran `internal/sv`,
  `internal/newapp`, `internal/update` and `internal/toolchain` with
  `-count=1`.
- `go vet -tags skgo_qualification ./example/...`.
- A rebuild of `internal/sv/sv-addon.js` from source (`vp install
  --frozen-lockfile && vp run build` in a scratchpad copy of `internal/sv`).
  It is **byte-identical** to the committed bundle, so the hand-visible
  one-line bundle diff is the real build output.
- In a `git archive e0fa2379` copy under the scratchpad:
  - `vp install --frozen-lockfile` in `example/web`,
    `plugins/cli/example/web`, `plugins/native-shell/example/web` and
    `internal/sv`
  - `vp run check` in `example/web` (1280 files) and `plugins/cli/example/web`
    (344 files), each with 0 errors and 0 warnings
  - `just build`, then `go test -count=1 -tags skgo_qualification ./example
    -run
    'TestBuiltClientHandoff|TestMiddlewareTransforms|TestARenderedPageDoesNotRepeatItself'`
    with Lightpanda: all three pass, and the Vitest handoff selects and
    passes exactly 1 test
- The real VitePlus 1.8.0 `vp toolchain --json vite vitest` graph, from the
  installed project-local CLI. I changed `"scope": "local"` to `"global"`
  because this machine's global CLI is 1.7.0. The updater's own
  `parseVPToolchain` accepts it as `{Core:8.3.8001 Vitest:5.1.1}`. I ran this
  as a throwaway test in the scratch copy.
- The `skgo new` gate from a binary built at `e0fa2379`, with this machine's
  global `vp v1.7.0`. It refuses: "project creation requires VitePlus 1.8.0 or
  newer; … reported "vp v1.7.0"".
- A scratch-copy probe that added `vp v1.9.0-beta.1` and `vp v1.8.1-rc.1` as
  accepted cases to `TestCreationUsesQualifiedVPEnvironment`. Both pass (see
  finding 4).

Not run:

- A real `skgo new` from this checkout under VitePlus 1.8.0 (finding 3). The
  global CLI here is 1.7.0, and `~/.vite-plus` holds 1.3.0, 1.6.0 and 1.7.0
  only.
- An existing-application upgrade (finding 3).
- The rest of the `skgo_qualification` suite, and `skgo_dev_integration`.
- `GOWORK=off` builds and tidy diffs. This commit changes no `go.mod`.

## Round-02 dispositions

| Round-02 finding | Status at `e0fa2379` |
| --- | --- |
| 1. Kit 3.4 document ETag rules | **Fixed in code** by `57fe2446`, which ports the MurmurHash3 byte ETag with the application, `no-store` and nonce guards. The `ephemeral/sveltekit-current/SKILL.md` "Verified 3.4.0 changes" paragraph still omits the ETag rewrite (finding 4). |
| 2. Development prerender method; span `file` attribute | **Fixed** by `57fe2446`. |
| 3. Native-shell release example hand-edited to an unreleased pairing | **Fixed** by `e27a50a9`. The example is back on published adapter `0.46.3` with Kit 3.2.0 and VitePlus 1.6.0, and its frozen install passes. |
| 4. No existing-consumer validation | **Open.** It is now explicitly deferred (finding 3). |
| 5. VitePlus and Vitest neither adopted nor recorded | **Fixed.** VitePlus 1.8.0, core 8.3.8001 and the bundled Vitest 5.1.1 are adopted and recorded. Everything is current with npm except `@types/node` 26.6.10, which is hours old. |
| 6. Record not checkpointed; compatibility journal not updated | **Half fixed.** Worklogs are committed with their changes. `SVELTEKIT_COMPATIBILITY.md` still stops at 3.1.1 (finding 4). |

## Findings

### 1. Issue — verifiable divergence: the shipped guide pages and the agent skill state a VitePlus minimum that `skgo new` and `@skgo/sv` refuse

This candidate raises the minimum VitePlus version for creation to 1.8.0 in
two places:

- `internal/newapp/environment.go:54`, through `toolchain.VitePlus`
- `internal/sv/sv-addon.source.js:257-258`, together with its bundle

It updates two documents to match: `README.md:22` and
`internal/newapp/gofiles/README.md.tmpl:9-10`. Three other user-facing
documents still say 1.6.0:

- `cmd/skgo/faq.md:11`: "Install VitePlus 1.6.0 or newer and let it resolve
  pnpm."
- `cmd/skgo/sv-add-ons.md:20`: "It requires VitePlus 1.6.0 or newer".
- `skills/skgo/SKILL.md:130`: "Development currently requires exactly Go
  1.27.4 … and VitePlus 1.6.0 or newer".

`ephemeral/guide-pages/SKILL.md` says the first two are guide pages that
"documentation builds extract … from the tagged release". It also names the
third as the home for "setup detail meant for a user's agent". So a release
cut from this candidate would publish docs telling users that VitePlus 1.6.0
or 1.7.0 works. The gate rejects both. I reproduced the refusal with 1.7.0
above.

The gap came in with the branch's own `75141ba9`, which moved the floor from
1.6.0 to 1.7.0 and updated only the two READMEs. `e0fa2379` repeats that
partial update. The branch's first upkeep worklog already records this exact
class of correction: "root and package setup guides directing users to … VitePlus
1.3.0 even though `skgo new` rejects that VitePlus version".

Expected repair: update the three statements from current code (1.8.0 or
newer). `docs/index.html:140,160` is also stale (Go 1.27.2, VitePlus 1.3.0,
"refuses other VitePlus versions"). It is protected by `CLAUDE.md` ("Never write
to `docs/` without permission"), so it needs the owner's permission, not a
silent skip.

### 2. Issue — the `example/mise.toml` VitePlus bootstrap has been missed by two adoptions and is now below the project's own minimum

`example/mise.toml:5` still pins `"npm:vite-plus" = "1.6.0"`. Every earlier
VitePlus adoption advanced this line together with the frontend pin:

- `3b382953` moved it from 1.0.0 to 1.3.0
- `4f8ab3b6` moved it from 1.3.0 to 1.6.0

The branch's 1.7 commit (`75141ba9`) and its 1.8 commit (`e0fa2379`) both
leave it alone.

This file is the mise environment for CI, not only for local contributors:

- Every qualification job runs `jdx/mise-action` with `working_directory:
  example` and `export_path: true` (`.github/workflows/qualification.yml:44-50`).
- That job's first `vp install --frozen-lockfile` then runs under the 1.6.0
  bootstrap, before `web/node_modules/.bin` exists.
- The development job's `TestRealSessionApplicationGeneration` finds `vp`
  through `exec.LookPath` (`internal/devserver/session_integration_test.go:655`).

I did not observe a failure. The project-local 1.8.0 CLI wins once installed,
and a frozen install under a 1.7.0 global CLI succeeded here. But a fresh
`example/` environment now starts on a CLI version that
`skgo new` and the README call unsupported. No pin test covers this line:
`internal/toolchain/pins_test.go` checks `go.mod`, the example manifest and
the lockfile's engines, but not `mise.toml`.

Expected repair: advance the bootstrap to `toolchain.VitePlus`. Optionally,
add a pin contract next to `TestGoMatchesModule` so the next adoption cannot
miss it.

### 3. Issue — incomplete requirement: no real generated-consumer or existing-consumer run under VitePlus 1.8.0, though the 2026-11-19 decision classed them as release requirements

The new worklog finding says the CLI/core pair is pinned "in both generated
consumers". Those are the two checked-in examples, `example/web` and
`plugins/cli/example/web`. My frozen installs, checks, build and handoff
confirm them. No record shows a `skgo new` from this checkout:

- Every `internal/newapp` creation test drives a fake `vp`.
- The CI "Generated consumers" job runs compiler and process witnesses, not
  `skgo new`.
- On this machine, a real creation cannot pass the gate. The global CLI is
  `vp v1.7.0`, `~/.vite-plus` has no 1.8.0, and the gate refuses (reproduced
  above).

This candidate changes the creation path's version gate in both the Go
command and the sv add-on, so a fake-`vp` contract is not the same as
observing it.

Existing-consumer validation is still open from round 02. The 2026-11-24
`decision` defers it "until the candidate has an adapter package that can be
selected and fingerprint-verified". But the 2026-11-19 decision says these
"are release requirements, not waived observations". The deferral's premise is
true for `update --complete-version`, which cannot select an unpublished
pairing. It does not rule out pre-publication proof in general: the 3.1.1
adoption advanced an edited v0.45.1 application through `kit-patch --apply`
with a packed adapter, then ran `--check`, a build, and byte-identical
serving. Its released consumers carry VitePlus 1.6.0 and core 1.6.0, so this
candidate moves them across:

- a core alias change from `1.6.0` to `8.3.8001`
- the Kit correction-identity change from 3.2.0 to 3.4.0

That migration is the case to observe.

One part of the risk is settled. The real 1.8.0 toolchain graph parses through
`parseVPToolchain` to exactly the core and Vitest versions the updater
fixtures assert.

Expected disposition: before publication, run one real `skgo new` with an
isolated VitePlus 1.8.0, the packed adapter, `--sv-addon file:` and
`--skgo-replace`. Then advance a released v0.46.3 application by the 3.1.1
route, or record a source-backed reason why that route no longer applies.
Until then, the candidate is not releasable under its own recorded decision.

### 4. Nitpick — test hygiene and carried-over records

- **Lost coverage.** `internal/newapp/environment_test.go` dropped its only
  case for "a prerelease of a newer version is accepted". The row `{"vp
  v1.8.0-beta.1", …, ""}` became the rejection row, and `vp v1.8.1` replaced
  the accepted one. The gate's behaviour is still right (my probe with
  `v1.9.0-beta.1` and `v1.8.1-rc.1` passes), but a regression that rejected
  every prerelease would now pass this table. `internal/sv/launcher_test.go:89`
  kept the equivalent `1.9.0-beta.1` row. Add one back here.
- **Formatting.**
  - `example/middleware_test.go:11` keeps an empty line inside the import
    block where `kithash` was removed. Deleting that unused import was a real
    repair: it fixed the `skgo_qualification` compile break that `57fe2446`
    introduced, and the worklog's `correction` records it.
  - `internal/update/alignment_test.go:381` is under-indented. This came from
    earlier in the branch.
  - Both files fail `gofmt -l`. No gate runs `gofmt`, so nothing catches this.
  - In `internal/sv/launcher_test.go:89-95`, the rewritten JS fixture rows mix
    tab-plus-space indentation with the surrounding two-space rows.
- **Records carried over from round 02 #1 and #6.**
  - `ephemeral/sveltekit-current/SKILL.md:97-101` still lists the Kit 3.4.0
    changes without the ETag rewrite that `57fe2446` ported.
  - `SVELTEKIT_COMPATIBILITY.md` still has no 3.2.0 or 3.4.0 entry, although
    its procedure (steps 3 and 6) calls for one on adoption.

## Observations that are not findings against this candidate

- The lockfiles change only what VitePlus 1.8.0 brings:
  - VitePlus, its platform packages and core 8.3.8001
  - Vitest and `@vitest/*` 5.1.1
  - `tsrs` beta 4
  - three small transitive bumps (`ws`, `magic-string`, `tinybench`)

  Kit keeps `patch_hash=0d35d370…`. The `minimumReleaseAgeExclude` entries
  cover every package under a day old at adoption time. The `vite@*` override
  and peer rule name the exact core alias, as the workspace comment requires.
- `toolchain.VitePlusCore` has no production consumer. Only
  `pins_test.go:53` reads it, and the updater takes the core from the live
  graph. That matches its doc comment and is not a defect.
- `release.yml:167` uses `voidzero-dev/setup-vp@v1` with no version pin. It
  only packs the adapter, it existed before this branch, and it is outside
  this lane.
- Because the creation minimum is the example pin, raising the pin refuses
  every VitePlus 1.7.0 user one day after 1.8.0 shipped, including this
  machine. This is the deliberate design from `43dfedb9`. Finding 1 makes it
  worse, because the docs say otherwise.
- `@types/node` 26.6.10 appeared on npm at 07:36Z today, inside the release-age
  window. Leaving it at 26.6.6 for this lane is reasonable.
- The native-shell example remains on its published pairing: adapter 0.46.3,
  Kit 3.2.0, VitePlus and core 1.6.0, and `skgo v0.41.0`. Its frozen install
  passes. This is the intended state after `e27a50a9`.

## Outcome

material findings remain

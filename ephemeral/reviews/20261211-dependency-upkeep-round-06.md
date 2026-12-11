# Dependency upkeep adversarial review, round 06

Target: committed candidate `7c83bb40` against `origin/main`, before subsequent working-tree repairs. Inspected repository instructions, skill rules, release and qualification history, the source and dependency diff, installed Kit 3.5.2 renderer/respond implementation, and live VitePlus and package metadata. The two maintained frontend checks/builds, fresh generated consumer and Go qualification were reported passing by the implementer; existing-consumer migration and release handoff were still pending when review began.

## Findings

### Issue: document ETag handling misses Kit nonce and application-tag cases

At `document.go:1100-1108` in the reviewed commit, Go suppresses generated tags only when `ScriptNeedsNonce` is true. Kit 3.5.2 `src/runtime/server/page/render.js:625-635` also suppresses them when the app template contains `%sveltekit.nonce%` or a style needs a nonce. `document_assemble.go:418-428` substitutes that template marker independently of script policy, so a real app template with that marker and no script policy gets a Go-generated ETag while Kit deliberately produces none. Also, when an application sets `ETag: "app-v1"`, the local `etag` stays empty; an `If-None-Match: "app-v1"` request returns 200, while Kit `runtime/server/respond.js:575-586` revalidates the final response tag and returns 304. These are user-visible compatibility differences in the new 3.4 ETag implementation. The implementer was notified and began repairs during review; this finding concerns the named commit.

### Issue: direct frontend dependency and tool remain behind current stable

`example/web/package.json` pins bits-ui 2.22.0; a live `vp info bits-ui version` returned 2.24.0. `Justfile:55` installs `golang.org/x/tools/cmd/goimports@v0.53.0`; live `go list -m ...@latest` returned v0.54.0, which is also the candidate's module version. The scheduled task requires current supported dependencies and tools, so both need qualification or a concrete compatibility reason to remain pinned.

### Issue: existing-consumer migration is not yet demonstrated

The scheduled task explicitly requires existing-consumer validation before release. Prior review `ephemeral/reviews/202611251025-dependency-upkeep-round-03.md:206-246` identifies the released v0.46.3 consumer migration as a separate requirement, since Kit correction identity and VitePlus core alias change. The checked-in example builds and fresh scaffold are useful but do not exercise upgrading that existing app. No new evidence of that migration was available during this review. Complete it or document a source-backed obstacle before marking the candidate release-ready.

### Nitpick: qualified VitePlus fixture does not describe the actual version

At the reviewed commit `internal/update/alignment_test.go:19,55-56` calls its graph VitePlus 1.10.0 but pins Vitest 5.1.1 and Vite 8.3.8. Actual `vp toolchain --global --json vite vitest` reports Vitest 5.1.2 and Vite 8.4.2, with core 8.4.2000. Runtime parsing reads the graph dynamically, but the purported qualified fixture is misleading and cannot test the actual graph. The implementer was notified and began repairing it.

Outcome: material findings remain.

# Dependency upkeep adversarial review, round 07

Target: `codex/dependency-upkeep-20261116` at `96e35a4e` (clean tree), the complete candidate against `origin/main`. That is 22 commits, 126 files, Kit 3.2.0 → 3.5.2, VitePlus 1.6.0 → 1.10.0 (core alias → 8.4.2000), Svelte 5.60.2, Go 1.27.5, and the module refreshes. Inspected:

- repository instructions, the `sveltekit-current` skill and the compatibility journal
- the round 01–06 reviews and the dependency worklogs
- the full source diff
- the installed Kit 3.5.2 source: `page/render.js`, `respond.js`, `remote-functions.js`, `form-utils.js`, `page/hash_bytes.js`, `app/server/remote/shared.js`
- live npm, Go proxy, Node and GitHub release metadata, checked 2026-12-11 ~14:00Z
- the two `/tmp/skgo-upkeep-20261211` consumer directories the worklog cites

Run by this reviewer on the head:

- `just test`'s full Go selection across all workspace modules: pass.
- `vp run check` in `example/web` (1291 files) and `plugins/cli/example/web` (347 files): 0 errors, 0 warnings.
- `just build`, then `go test -tags skgo_qualification -count=1 ./example/...`: pass, including `TestBuiltClientHandoff` on local Lightpanda 1.0.7.
- `internal/sv` rebuilt from a frozen install in a scratch directory: the result is byte-identical to the committed `sv-addon.js`.
- `kithash.Bytes` goldens: match Kit 3.5.2 `hash_bytes` run under Node for the same inputs.
- Behaviour probes were added with `go test -overlay`. No repository file was changed.

## Round 06 dispositions

- **Document ETag (nonce, application tag):** fixed. `document.go:1100` now keeps an application `ETag` for revalidation and skips generation whenever the request nonce reaches the document. Kit's `needs_nonce` covers three cases: script, style and template nonces. The nonce reaches the document only in those cases, so the two conditions are equivalent in practice. Covered by `TestApplicationETagRevalidatesThroughHandler`, `TestTemplateNonceSuppressesETagWithoutScriptPolicy` and `TestFiniteDocumentRevalidatesApplicationETag`.
- **bits-ui 2.24.0 and goimports v0.54.0:** fixed.
- **Qualified VitePlus fixture:** fixed. It now uses Vite 8.4.2 and Vitest 5.1.2.
- **Existing-consumer migration:** only partly addressed. See Issue 2.

## Findings

### Issue 1: form gap limit rejects valid submissions that Kit accepts

`internal/formdata/convert.go:216-228` applies Kit's 1000-hole limit while it is still building the value. `arrayNode.set` refuses any write that would push the running hole count over `maxGaps`, and decrements the count only when a later write fills a hole.

Kit applies the limit to the finished value instead. `form-utils.js:255-261` runs `convert_formdata` and then `check_gaps(data)`, which counts `value.length - Object.keys(value).length` on the completed arrays (`form-utils.js:146-170`).

The result: any FormData submission with more than 1001 indexed entries that arrive out of ascending order is refused, even though it has no gaps at the end. A newest-first list such as `items[1001]`, `items[1000]`, …, `items[0]` is a realistic example.

Reproduced on the head with an overlay test that calls `Convert`:

- the 1002 entries in descending order return `skgo: malformed form submission: too many missing array indexes`;
- the same entries in ascending order are accepted.

Kit accepts both. JavaScript writes `arr[1001]` into a sparse array, and the final count is 0.

Affected paths:

- every non-binary submission: the remote-form fallback and the progressive-enhancement document form at `document_form.go:172`;
- `ConvertRaw` (`document_form.go:252`), which uses the same incremental state.

The binary path is correct, because `checkParsedGaps` counts after parsing. I also probed it with a 599-hole array referenced twice: it is counted once, as in Kit.

**Expected repair:** keep the allocation guard Go needs, since a Go slice materialises its holes. Hold indexed children sparsely, for example as an index→value map plus a max index, while converting. Apply Kit's limit to the final hole count. Only then settle into `[]any`. The final size is bounded by the entry count plus 1000. Add the descending-order fixture as a literal contract.

### Issue 2: existing-consumer validation did not exercise the released-consumer migration

The worklog says the v0.46.3 CLI created `/tmp/skgo-upkeep-20261211/existing` "with Kit 3.2.0 and released adapter". It was then advanced with `kit-patch --apply`, a packed adapter and a local Go replace.

That app was created on this machine, whose global VitePlus is 1.10.0. The v0.46.3 add-on takes the catalog from the VitePlus that is installed (`git show v0.46.3:internal/sv/sv-addon.source.js:297-309`). The "existing" app's `pnpm-workspace.yaml` catalog is the same as the fresh scaffold's: `vite-plus: 1.10.0` and `vite: npm:@voidzero-dev/vite-plus-core@8.4.2000`. So is its `storybook@10.6.2>vite-plus: 1.10.0` peer rule.

A real v0.46.3 consumer was scaffolded under that release's qualified VitePlus 1.6.0 and core 1.6.0. Round 03 (lines 228-246) and round 06 named two migrations to observe:

- the move from core alias `1.6.0` to `8.4.2000`;
- the Vitest/peer-rule realignment.

This run exercised neither. Only the Kit correction-identity change was covered.

There is a second gap. The user-facing upgrade path, `skgo update` (`internal/update`: VitePlus alignment and the Storybook peer key), never ran against a real app; only fake-`vp` contracts cover it. There is also no before-state of the app (no git history, no snapshot), so "existing" cannot be distinguished from a second fresh scaffold.

**Expected disposition:** create the consumer with an isolated VitePlus 1.6.0, which `~/.vite-plus` can host. Commit or snapshot it. Advance it with the candidate's `skgo update` (or `kit-patch --apply` plus the documented update steps) and the packed adapter. Then run the frontend check and build, `kit-patch --check`, a `GOWORK=off` build, and a real request. Record the catalog and lock deltas.

### Issue 3: direct dependencies and pinned tools still behind current stable, with no recorded reason

The scheduled requirement is current stable dependencies and tools. Each pin below was published at least a day before the candidate commit (2026-12-11 13:29Z) and has no compatibility note:

| Pin | Candidate | Current stable | Where |
| --- | --- | --- | --- |
| `go.opentelemetry.io/otel/sdk` (direct, root module) | v1.47.0 | v1.48.0 (2026-12-03) | `go.mod:12` |
| Storybook / create-storybook / `@storybook/sveltekit` (generator pin) | 10.6.2 (2026-10-12) | 10.6.10 (2026-12-01) on the same line; 11.0.x since 2026-12-01 | `internal/newapp/newapp.go:132`, `internal/sv/sv-addon.source.js:301-307`, `internal/update/alignment.go:22` |
| pnpm (`toolchain.PNPM`, every `devEngines`) | 12.14.0 (2026-10-15) | 12.29.0 (2026-12-10); 12.28.0 (2026-12-07) | `internal/toolchain/pins.go`, all web `package.json` |
| Node (dev/CI runtime) | 24.22.0 | 24.24.0 (2026-12-07); 26.15.0 is also LTS | `example/mise.toml` |
| Lightpanda (CI handoff browser) | 1.0.1 (2026-10-15) | 1.0.7 (2026-12-04) | `scripts/ci/install-lightpanda.sh:11` |

Notes on each pin:

- **otel/sdk:** root `go.mod` now mixes OTel 1.48.0 API/trace with SDK 1.47.0. Its own tests run on the older SDK, while `example/go.mod` uses 1.48.0. The worklog's "OpenTelemetry 1.48.0" claim is therefore true only partly.
- **Storybook:** every generated app installs 10.6.2. The fresh consumer's own `debug-storybook.log` warns that it is behind. The peer exception is keyed to that exact version in three places, so any move must update all three together.
- **pnpm:** `cmd/skgo/faq.md` says SKGo "qualifies one VitePlus release with one pnpm". VitePlus moved four minors without pnpm being re-qualified.
- **Lightpanda:** local qualification runs 1.0.7, so CI and the local client handoff check now run different browsers.

**Expected repair:** advance each pin and qualify it. If a pin must stay, record a source-backed reason. For a major Storybook 11 move, that reason could be the generated-app Storybook build and the peer range.

Watch items, not findings, because they fell inside the one-day release-age window at commit time:

- tsdown 0.23.10 (2026-12-10 13:53Z) is now eligible;
- `github.com/mark3labs/mcp-go` v1.9.0 (2026-12-11 13:12Z) affects `plugins/cli` and `plugins/cli/example`;
- Lightpanda 1.0.8 (2026-12-11).

TypeScript 7.0.2 stays out correctly: Kit's peer range is `^6 || ^7.1`, and 6.0.3 is the newest 6.x.

### Issue 4: release requirement not started

- No PR exists for this branch.
- The branch is not on `origin`; only an older `codex/dependency-upkeep` exists.
- The latest release is still v0.46.3 (2026-11-17).

After publication, these steps remain:

- the post-release `brew update` / `brew reinstall --cask tylergannon/skgo/skgo` check that CLAUDE.md requires;
- advancing `plugins/native-shell/example`, which deliberately pairs with published adapter 0.46.3 and Kit 3.2.0, through `skgo update --complete-version`;
- a published-consumer adoption.

Issues 1–3 should be resolved before the release is cut.

### Nitpick: doubled article in a new comment

`internal/formdata/formdata.go:259-260` reads "…second element. A / a missing entry means no refreshes."

### Nitpick: public status pages misstate the Kit version

`docs/index.html:29` says "skgo uses SvelteKit 3.1.0". `SVELTEKIT_COMPATIBILITY.md` has no entry after 3.1.1, although its own procedure (step 6) says to update it on adoption. Both were already stale on `main`. A release that targets 3.5.2 makes the public page more wrong. `docs/` needs the owner's permission, so either get that permission or explicitly retire these documents.

## Checked and not a finding

- **Kit 3.3.1 (remote values awaited in a server load are left out of the page):** Go records remote answers only from the goja render dispatch (`document.go:999-1072`). Go server loads never populate `__sveltekit_*.data`, so the behaviour already matches.
- **Kit 3.4 HTTP method enforcement for remote functions:** the new prerender GET check follows the existing routed pattern for every kind. Go returns HTTP 405 where Kit's runtime wraps the error in an HTTP 200 JSON envelope. This divergence existed before this candidate and applies to every kind.
- **Command `refreshes`:** an explicit `null` is rejected and an omitted field is accepted. Malformed keys answer 400, which matches `create_requested_map`.
- **Form paths:** the canonical-index path regex and `MAX_ARRAY_INDEX` match `form-utils.js:615-635`.
- **Plugin modules on skgo v0.41.0/v0.43.0:** kept deliberately for native-plugin identity (worklog correction of 2026-12-11).
- **Kit queue patch:** renamed without content change. The worklog records an unchanged stock queue hash.

Outcome: material findings remain (Issues 1–3). The candidate is not release-ready.

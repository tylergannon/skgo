# Dependency upkeep review — 2026-11-18 round 01

Review target: the current implementation in worktree
`/Users/tyler/.codex/worktrees/dependency-upkeep-20261116/skgo`, branch
`codex/dependency-upkeep-20261116`: commit `7a2ddb77` (`chore: refresh Go
dependencies`) on `origin/main` `ddfcc5a8`, plus the uncommitted working tree
(18 modified files, written 2026-11-18 08:12–08:14 local).

Authoritative sources: the `keep-skgo-dependencies-current` automation prompt
(`~/.codex/automations/keep-skgo-dependencies-current/automation.toml`) and its
`memory.md`, `CLAUDE.md`, the `agent-protocol` skill, and the two upkeep
worklogs. The launch prompt contained no scope narrowing to ignore.

## Evidence inspected

- `git diff HEAD` in full (all eight `go.mod`/`go.sum` pairs, `go.work.sum`,
  `remote_live_test.go`) and `git show --stat HEAD`.
- `remote_live.go` (`serveLive`) for the test change; `internal/pluginbuild/build.go`,
  `Justfile`, `go.work`, `internal/toolchain/pins.go`, `example/web/pnpm-workspace.yaml`,
  `example/web/package.json`, CI workflows.
- `just test` on the working tree: passed (exit 0).
- `go test -count=20 -race -run TestLiveCancellationTearsDownOnceAndDropsLateValues .`: passed.
- `GOWORK=off go mod tidy -diff` and `GOWORK=off go build ./...` in each of the
  eight modules, repeated on `git archive` exports of `HEAD` and `origin/main`
  for the two example modules.
- `GOWORK=off go list -m -u all` per module: no direct Go dependency has a
  pending update other than the intentionally local `skgo` requirements.
- Live npm registry (`registry.npmjs.org`, 2026-11-18 14:17Z) and `go.dev/dl`.

Not run: `TestBuiltClientHandoff`, `vp run check`, `vp run build`. No proof of
them exists for the current working tree either (finding 3).

## Findings

### 1. Issue — verifiable bug: the working tree breaks `plugins/cli/example` outside the workspace

The uncommitted change raises `plugins/cli/go.mod:10` from `skgo v0.43.0` to
`v0.46.3` but leaves `plugins/cli/example/go.mod:14` at `v0.43.0`. The example
requires `plugins/cli`, so its own requirement is now below what its graph
needs.

Reproduction, in `plugins/cli/example`:

```
$ GOWORK=off go mod tidy -diff
-	github.com/tylergannon/skgo v0.43.0
+	github.com/tylergannon/skgo v0.46.3
$ GOWORK=off go build ./...
go: updates to go.mod needed; to update it:
	go mod tidy
```

The same two commands exit 0 on `HEAD` (`7a2ddb77`) and on `origin/main`, so
this is a regression introduced by the working tree. `just test` does not see
it because the workspace hides it. `GOWORK=off` is the mode the product gives
generated consumers (`cmd/skgo-native-release/notes.go:66`), and the earlier
upkeep worklog (`ephemeral/worklog/2026111105-dependency-upkeep.md`) names
isolated-module hygiene in this exact module as something to repair, not
regress.

The bump also contradicts the candidate's own recorded decision
(`ephemeral/worklog/202611161115-dependency-upkeep.md`, fourth entry; `memory.md`
2026-11-17): modules "retain their established local replacement requirement
versions after go get attempted to substitute the published SKGO v0.46.3". The
working tree applies that substitution to `plugins/cli`, `plugins/native-client`,
`plugins/native-shell` and `plugins/windows-shell` (`v0.41.0`/`v0.43.0` →
`v0.46.3`) and not to the two examples. Either policy can be coherent; the
current mix is not, and nothing records why it changed.

### 2. Issue — incomplete requirement: the frontend line is no longer current against live npm

The request says: "Compare the supported toolchain and dependencies with
current stable upstream releases, including live npm SvelteKit latest."

The worklog's standing decision is "Frontend pins are current at Kit 3.2.0,
Svelte 5.57.3, VitePlus core 1.6.0, Vitest 5.1.0". Live registry `latest` at
review time:

| Package | Pinned | npm `latest` | Published |
| --- | --- | --- | --- |
| `@sveltejs/kit` | 3.2.0 (`internal/toolchain/pins.go:16`, `example/web/package.json:21`) | 3.3.1 | 2026-11-17 21:59Z (3.2.1 and 3.3.0 earlier the same day) |
| `svelte` | 5.57.3 | 5.58.0 | 2026-11-18 06:56Z |
| `vite-plus` | 1.6.0 | 1.7.0 | 2026-11-17 03:34Z |
| `vitest` | 5.1.0 | 5.1.1 | 2026-11-18 07:35Z |

`vite-plus` 1.7.0 was already published before the 2026-11-17 11:03Z run that
recorded the VitePlus line as unchanged. The working tree was refreshed today
for Go modules (Goja pseudo-version `20261118114658`), but the frontend
comparison was not redone and the worklog still asserts currency. Releasing
this candidate as it stands publishes a version pinned to a Kit that the
automation's own "exact freshness contract" (worklog 2026-11-11, first entry)
treats as stale. Keeping Go and frontend in separate candidates is a recorded
and reasonable decision; the gap is that the Kit 3.3.x lane is neither started
nor recorded as pending.

### 3. Issue — the recorded proof and review gate name a commit that is not the current implementation

`memory.md` (2026-11-17) records `just test`, both `vp run check` runs, both
`vp run build` runs and `TestBuiltClientHandoff` as passing on `7a2ddb77`, and
gates publication on an independent review that "clears commit `7a2ddb77`".
The implementation under review is that commit plus 18 uncommitted files that:

- move Goja, the in-process renderer runtime, to a newer pseudo-version
  (`20261116234614-2eded47d7035` → `20261118114658-c834042d0ac7`), along with
  `regexp2/v2` 2.13.1, `x/net` 0.63.0, `x/tools` 0.53.0 and `pprof`;
- change `skgo` requirement versions in four plugin modules (finding 1);
- change a test (`remote_live_test.go`).

None of this is in the worklog, and there is no checkpoint commit
(`agent-protocol` item 4). The only check I can confirm on the current tree is
`just test`, which `CLAUDE.md` says is "not proof of work". The request
requires "generated-consumer and existing-consumer validation"; for a Goja
change the relevant evidence is the built client handoff, and none exists for
this Goja revision. A review that clears `7a2ddb77` would not cover what would
actually be pushed.

### 4. Nitpick — `x/tools` moved without its sibling pins

`go.mod:17` now requires `golang.org/x/tools v0.53.0`, while `Justfile:55`
still installs `goimports@v0.52.0` and `plugins/native-shell/example/go.mod:39`
still lists `x/tools v0.52.0` (the only module graph left behind;
`go list -m -u` reports it). Nothing fails because of it.

### 5. Nitpick — unrecorded test change in a dependency-metadata candidate

`remote_live_test.go:170-212` adds a `cleanupDone` channel and waits for it
before asserting the cleanup count. The change is correct: `serveLive` returns
on `ctx.Done()` (`remote_live.go:103-106`) without waiting for the producer
goroutine, so the old assertion could read `cleanups` before the producer's
`defer` ran. It is a test-only race fix and passes 20 runs under `-race`. It
belongs in the worklog with the failure that prompted it, since the worklog
describes the candidate as "focused on dependency metadata".

## Observations that are not findings against this candidate

- `plugins/native-shell/example` does not compile with `GOWORK=off`
  (`skgo.HookValues returns 2 values`, tracked `internal/skgo/params/skgo_gen.go`
  against released `v0.41.0`). This reproduces identically on `origin/main`.
- The working tree repairs a defect in `HEAD`: `7a2ddb77` left
  `plugins/native-shell/example/go.sum` carrying `skgo v0.46.3` hashes while
  `go.mod` required `v0.41.0`; the working tree restores the `v0.41.0` entries
  and that module is tidy again.
- Direct Go dependencies are current, Go 1.27.4 is the current stable release,
  and Staticcheck `v0.8.2` is its latest.

## Outcome

material findings remain

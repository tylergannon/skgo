# skgo

A Go server for SvelteKit. The frontend stays plain SvelteKit; Go owns the
process and answers every server endpoint: remote functions, server loads,
actions, hooks and `+server` routes. Kit's JavaScript for those is a generated
stub that throws. In production, kit's own renderer runs in-process on goja
(pure Go, no cgo) from a pool of runtimes, and no application I/O runs in
JavaScript. One binary; Node is build-time only. `skgo dev` uses native
Vite/Kit SSR and HMR, calling Go for application logic
(`ephemeral/projects/dev-server/`).

## Workflow

- Invoke the `agent-protocol` skill at session start and after compaction.
- Never write to `docs/` without permission.
- `vp` owns the frontend toolchain (`vp install`, `vp run`, `vp exec`,
  `vp dlx`). Never call pnpm or npm directly.
- After a release publishes, run `brew update` and
  `brew reinstall --cask tylergannon/skgo/skgo`, then check `skgo` reports it.
- Start a watcher on every dispatched run's pid so you wake when it exits.
- Fix problems real code or users hit, not hypotheticals.
- Guide pages and README: `ephemeral/guide-pages/SKILL.md`.
- Runner images, native services, fleet configuration and cache maintenance are
  owned by `tylergannon/github-actions-runner`. Application workflows own their
  build commands and tool selection. Update/deploy runner infrastructure there;
  do not recreate repository-specific Docker or launchd runner fleets.

## Upstream adoption

- Keep every dependency on its latest stable release, including VitePlus,
  SvelteKit and Svelte. If a newer release appears during upkeep, adopt it
  and continue in the same run. Never freeze the target or defer the upgrade
  to the next scheduled run.
- Review every intervening Kit and Svelte release and compare the source.
  Implement new features and changed behavior SKGo owns in Go or the adapter.
  Adopt upstream capabilities that improve SKGo or replace workarounds.
  Demonstrate the behavior in SKGo, including changes inherited from upstream.
- Fix ordinary compatibility, build, test and infrastructure failures. Push
  the work to a PR early. Prove both new apps and upgrades from the published
  release, then carry the work through independent review, CI, merge, release
  and verified downstream adoption. Recheck upstream before declaring success.
- Ask Tyler to decide how to upgrade only in the rare case where a breaking
  change makes proceeding without his judgment dangerous, unwise or very
  likely to produce a faulty result. Explain the options and recommend one.
  Pause only the affected work.

## Unattended work

When Tyler's decision is needed or progress is impossible after exhausting
available recovery, notify Georgia immediately. Write one plain-text message
to `~/.georgia/inbox/YYYYMMDDTHHMMSSZ-skgo-<random>.eml` using UTC. Follow
`~/.georgia/README.md`. Include the impact, attempted fixes, recommended next
step and conversation link. Verify delivery and report any delivery failure
in the originating conversation. Continue all independent work. Routine
failures under active repair need no alert.

## Rules

- Kit is the spec. Read `example/web/node_modules/@sveltejs/kit` before any
  design question; a mirrored feature obeys kit's constraints. Kit 3 breaks
  model priors: read `ephemeral/sveltekit-current/SKILL.md` first.
- Write Go and test with `go test`. JavaScript only where kit requires it.
- Build the product, not ledgers, proof directories or status documents.
- Delegate missions, not methods: the capability, kit as spec, the proof
  that will be accepted, constraints, and what the agent owns.

## Testing

- Tests let agents check quickly that a change broke nothing else. Passing
  tests are not proof of work, not the definition of done, and do not by themselves authorize
  a release.
- Contracts are Go tests at the real handler with literal fixtures. A test
  that needs a running server is named for what it checks, lives in the
  package it checks, and lets Go own the server and its cleanup. There is no
  separate browser suite, directory or recipe.
- Run a browser only for what needs one: Kit's client adopting the HTML and
  data Go rendered. `example/web/tests/client-handoff.test.ts` is the one
  check, a Vitest test driving Lightpanda, a headless browser with no layout
  (`brew install lightpanda-io/browser/lightpanda`; CI's pinned release is in
  `scripts/ci/install-lightpanda.sh`). `TestBuiltClientHandoff` and
  `TestRealSessionClientHandoff` run it.
- `just test` takes seconds. Run an expensive command once and assert many
  times on its output. Test skgo's behaviour, never a dependency's.
- Never derive an expectation from the thing under test. Anchor it in a
  fixture or a literal.
- Skips are failures, and an empty selection is not a pass. No recipe means
  "done": someone looks at the running app.
- `skgo_qualification` tags compiler/process and built-example tests;
  `skgo_dev_integration` tags Vite/Go session checks.

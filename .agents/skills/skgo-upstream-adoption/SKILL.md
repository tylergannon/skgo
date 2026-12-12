---
name: skgo-upstream-adoption
description: Run SKGo's scheduled or explicitly requested upstream adoption workflow. Port SvelteKit and Svelte changes, keep all dependencies current, and deliver the release to consumers. For maintenance of SKGo itself, not ordinary app work or version inquiries.
---

# SKGo upstream adoption

Keep the SKGo users can install on the latest stable releases of all dependencies,
including SvelteKit, Svelte and VitePlus. Deliver the upstream functionality in
SKGo. A version change alone proves nothing about behavior.

Astra 6.3 owns upstream analysis, product decisions, integration and delivery.
Delegate scoped implementation to Sol 6.2 or Terra 6.1 once the required behavior
is clear. Give each worker the relevant upstream source, the SKGo surface it
owns and an observable acceptance case. Review the integrated result yourself.

## Find what users are missing

- Compare the latest published SKGo tag, `origin/main`, open PRs and any
  unfinished work. Start with `internal/toolchain/pins.go`, the actual manifests
  and locks across the repo, and each Go module. Resume useful work, including
  changes merged but still awaiting release or downstream adoption.
- Check live stable releases. Use `vp` for frontend tooling and inspect Go
  dependencies in each module. Check the VitePlus CLI and the core it resolves
  separately. If upstream moves during the run, incorporate the new release
  and recheck affected behavior in this run. Keep unrelated work moving.
- Read `ephemeral/sveltekit-current/SKILL.md` first. Review every intervening
  **SvelteKit and Svelte** release and migration note. Compare the exact
  published sources against the versions users have, including the installed
  Kit and Svelte sources under `example/web/node_modules`. Check for missed
  features even when pins match. Use `SVELTEKIT_COMPATIBILITY.md` for prior
  decisions and evidence. Verify old blocker claims against today's sources
  and the actual instructions.

## Implement the changes

For each relevant upstream change, trace how SKGo users encounter it.

- Port server behavior SKGo owns to Go. Compare routing, headers, loads,
  actions, remote functions, serialization and errors. Test the changed
  contract at the real handler with literal fixtures.
- Adopt new capabilities in the adapter, generator, CLI and development server.
  Look for workarounds that upstream now lets us retire. For example, when Kit
  adds an adapter preview hook, trace `internal/newapp`'s preview script and
  demonstrate a preview request reaching real Go application code.
- For inherited compiler, renderer and browser changes, demonstrate the
  affected behavior through SKGo. Check the Vite development path and the
  production Goja renderer where relevant, including client hydration.
- Update pins, patches, locks, examples, generated apps and upgrade logic
  together. Reassess each version-specific Kit patch against stock source.
  Update the compatibility journal and affected guidance. Respect the repo's
  `docs/` rule at that directory.

Push the first coherent change and open or update a PR early. Use its body
to connect upstream changes to implementations, observed results and source
reasons for anything inapplicable. Keep it resumable from a fresh checkout.

## Deliver and verify

1. Run the relevant Go contracts and the repo's qualification checks, including
   `skgo_qualification`, `skgo_dev_integration` and the existing client handoff
   where applicable. Inspect the running app. Generate a fresh app with the
   candidate. Separately, create and edit an app with the previous published
   CLI and adapter. Verify the original toolchain, including the actual
   VitePlus version. Save this baseline. Exercise the candidate migration on
   a copy with locally built artifacts and check that user edits survive.
2. Obtain independent review of both upstream coverage and the implementation.
   Fix findings and CI failures. Have the reviewer check subsequent changes.
   Squash-merge with required checks intact and verify the merge. Publish the
   qualified commit through the version tag workflow in `.github/workflows/release.yml`.
3. Verify the published artifacts and Homebrew installation per `AGENTS.md`.
   Run ordinary `skgo update` on the saved baseline now. It downloads the latest
   published CLI, so running it before publication would test the old release.
   Verify the CLI, adapter, app behavior and preserved edits.
4. In a current `skgo-project` worktree, follow the downstream adoption and
   measurement steps in `ephemeral/plans/toolchain-upkeep.md`. Update the
   site to the published SKGo and adapter pair, deploy,
   verify the live versions and behavior, and run `go run ./cmd/toolchaincheck`.
   Recheck all upstream versions. Resolve any remaining gaps in this run.

Report the PR, release, downstream deployment and behavior actually verified.
If everything is already current and demonstrated, finish quietly.

## Keep working and surface real blockers

Repair ordinary failures yourself. A checkpoint, an upcoming scheduled run
or a newly discovered dependency is never a reason to stop. Ask Tyler how to
upgrade only in the rare case where a breaking change makes proceeding without
his judgment dangerous, unwise or very likely to produce a faulty result.
Explain the options and recommend one. Pause only the affected work.

If that decision is needed, or an external obstacle prevents progress after
available recovery, notify Georgia immediately. Write one plain-text message
per incident to `~/.georgia/inbox/YYYYMMDDTHHMMSSZ-skgo-<random>.eml` using UTC
and the format in `~/.georgia/README.md`. Include impact, attempted fixes,
the recommended action and the originating conversation link. Verify file
delivery. Report the blocker and any delivery failure in the originating
conversation. Continue all independent work.

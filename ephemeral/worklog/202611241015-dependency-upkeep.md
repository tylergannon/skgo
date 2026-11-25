# Dependency upkeep — 2026-11-24

finding: Live npm advanced VitePlus from the candidate's 1.7.0 to 1.8.0, with separately versioned `@voidzero-dev/vite-plus-core` 8.3.8001. The candidate therefore cannot enter final review or publish unchanged. Its other frontend pins remain live: Kit 3.4.0, Svelte 5.59.1 and Vitest 5.1.1; Kit still declares TypeScript ^6.0.0, so TypeScript 7.0.2 remains excluded.

decision: Resume as a VitePlus 1.8.0 compatibility lane on top of 75141ba9, updating the version/core contract, generated consumer and frontend locks before re-running proof. Defer final existing-consumer upgrade proof until the candidate has an adapter package that can be selected and fingerprint-verified; pre-publication `update --complete-version` intentionally cannot validate an unpublished release pairing.

finding: `GOWORK=off go list -m -u all` also identifies newer indirect Go modules (including Goja and regexp2/v2). Keep those in a separately assessed Go refresh after the frontend compatibility lane; do not mix them blindly into the unreleased frontend candidate.

finding: VitePlus 1.8.0 keeps the qualified Node range and Vitest 5.1.1, but advances its separately versioned managed core to 8.3.8001. The release candidate now pins that exact CLI/core pair in both generated consumers, the project policy, the updater, and the sv add-on; frozen installs, consumer checks, the production build, and the ordinary Go suite pass.

correction: The retained candidate's `skgo_qualification` middleware test imported `internal/kithash` without using it, so `TestBuiltClientHandoff` could not compile even after a production build. Remove the dead import; the real built client then passed its one Lightpanda handoff test under the VitePlus-managed Vitest 5.1.1.

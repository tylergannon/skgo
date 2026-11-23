# Dependency upkeep — 2026-11-23

decision: Continue the retained Kit 3.4 candidate as a full VitePlus 1.7 compatibility lane: live npm records Svelte 5.59.1 and VitePlus 1.7.0 (managed core 8.3.8000) while the candidate still pins Svelte 5.58.0/VitePlus 1.6.0. The VitePlus release changes its managed runtime, so it needs real consumer validation rather than a lockfile-only refresh.

finding: VitePlus 1.7.0 reports a core package version of 8.3.8000, independent of the CLI version. The qualified toolchain contract now records that distinction explicitly, so project and updater alignment consume the reported core rather than assuming matching versions.

# Dependency upkeep — 2026-11-21

finding: Live VitePlus registry state is Kit 3.4.0, Svelte 5.59.1, VitePlus 1.7.0/core 8.3.8000 and Vitest 5.1.1. TypeScript 7.0.2 remains outside Kit 3.4.0's declared TypeScript 6 peer range.

correction: The published `@skgo/sveltekit-adapter@0.46.3` peers exactly with Kit 3.2.0. The native-shell release example cannot be advanced to the candidate's Kit 3.4.0 by hand; it must remain a published pairing and be advanced only through the released updater.

friction: The first isolated updater attempt used the package-local `node_modules/.bin/vp` symlink as an absolute `--vp` path. VitePlus resolves that symlink relative to its invocation path and failed in the scratch application. Use the installed version root's real `bin/vp` path for isolated updater proof.

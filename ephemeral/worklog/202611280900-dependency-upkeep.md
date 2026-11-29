# Dependency upkeep

- decision: Resume the retained Kit 3.4/VitePlus candidate only after advancing it to the verified live upstream patch; do not release the older 3.4.0 candidate.
- decision: Kit 3.4.1's queue source has the same verified stock hash as 3.4.0, so the bounded queue correction is retained under version-locked 3.4.1 metadata and patch filenames.
- decision: Mirror Kit 3.4.1's malformed-refresh and sparse-array protections at SKGo's Go request boundary; TypeScript 7 remains unsupported by Kit, so its current major is not adopted.
- finding: The candidate's broad suite initially failed only because Go fixture contracts still named the prior exact Kit identity. Advancing those fixtures and version-locked patch paths to the already-pinned 3.4.1 made `just test` pass. Both maintained generated consumers then passed `vp run check`, production `vp run build`, and checkout `kit-patch --check` against their installed 3.4.1 queue correction.
- correction: Independent review found that command `refreshes: null` collapsed into the omitted-field case. Preserve JSON field presence with `json.RawMessage`, reject explicit null before the handler, and keep omitted refreshes valid; a real-handler contract proves the distinction.

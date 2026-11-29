# Dependency upkeep adversarial review — round 04

## Target

`effffd9b` (`chore: advance SvelteKit compatibility to 3.4.1`) in the
dependency-upkeep worktree.

## Evidence inspected

- Repository instructions and the dependency-upkeep worklog.
- The complete commit diff and the surrounding remote/form handlers.
- Pinned Kit 3.4.1 source, including
  `src/runtime/server/remote-functions.js:create_requested_map` and
  `src/runtime/form-utils.js`.
- The updated Go contracts. The caller also supplied successful `just test`,
  generated-consumer `vp run check`, production builds, and `kit-patch --check`
  results; I did not treat those passes as a substitute for this inspection.

## Findings

### Issue — command refreshes `null` bypasses Kit's new malformed-refresh rejection

`remote.go:875-886` decodes `refreshes` directly into `[]string`. Go's JSON
decoder maps both an omitted field and an explicit `null` to a nil slice, and
`validateRefreshes` therefore succeeds. A command POST such as
`{"payload":"","refreshes":null}` reaches its handler and returns the
ordinary result.

That differs from the pinned Kit implementation:
`example/web/node_modules/@sveltejs/kit/src/runtime/server/remote-functions.js:534-542`
distinguishes only `undefined` as absent, then requires any supplied value to
be an array; `null` throws its 400 `Invalid refreshes` error. The binary-form
path has the intended strict behavior (`internal/formdata/formdata.go:271-285`),
so this leaves only commands incompatible with the 3.4.1 behavior this commit
claims to mirror. Preserve field presence while decoding the JSON command body
and reject explicit `null` (with a literal real-handler test), while retaining
an omitted `refreshes` field as valid.

## Outcome

material findings remain

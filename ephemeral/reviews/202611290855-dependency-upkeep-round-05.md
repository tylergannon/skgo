# Dependency upkeep adversarial review — round 05

## Target

Current dependency-upkeep branch through `cdb226d5` (`fix: reject null command
refreshes`), including the 3.4.1 compatibility update in `effffd9b`.

## Evidence inspected

- Repository instructions, the dependency-upkeep worklog, the full candidate
  diff from `fbb98a2a`, and the prior round-04 review and repair.
- The repaired command handler and its real-handler contract.
- Pinned Kit 3.4.1 source, especially
  `src/runtime/server/remote-functions.js:create_requested_map`.
- Current adapter metadata, toolchain pins, maintained consumer manifests and
  version-bearing user-facing/generated-app guidance.

## Findings

### Issue — release-facing and generated-app guidance still claims Kit 3.4.0

The candidate's exact runtime contract is 3.4.1:
`internal/toolchain/pins.go:16`, `internal/adapter/package.json:62`, and both
maintained consumer manifests pin that version. But the root
`README.md:8`, generated application template
`internal/newapp/gofiles/README.md.tmpl:45`, adapter guide
`internal/adapter/README.md:42`, and sv guide `internal/sv/README.md:14` still
tell users that the supported/patched target is 3.4.0.

This is not merely historical prose: `pins.go` explicitly says the generated
application README quotes the toolchain values, and generated projects now
receive the 3.4.1 correction filename and metadata. Publishing the candidate
as-is would give users an incorrect compatibility identity and stale patch
instructions precisely where the package's exact-version gate is enforced.
Advance those current references to 3.4.1 and keep their version/patch wording
consistent with the generated consumer before release. Repository instructions
require explicit permission before editing documentation, so obtain that
permission rather than silently changing the guides.

## Outcome

material findings remain

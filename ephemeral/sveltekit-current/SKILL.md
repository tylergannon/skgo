---
name: sveltekit-current
description: Map SvelteKit 3 behavior from skgo's pinned Kit source before changing the adapter, generated app, or example frontend.
---

# Current SvelteKit

Treat Kit as the specification. Before changing a mirrored feature, read its
implementation in the installed `example/web/node_modules/@sveltejs/kit`
package, verified as version `3.5.2` against the frozen lockfile. Each worktree
installs its own pinned package; do not depend on another checkout's ignored
reference directory. Use the official GitHub release for the target tag to
identify migrations since the prior pin.

Kit 3 facts that overturn older SvelteKit assumptions:

- Configuration is passed to `sveltekit(...)` in `vite.config.ts`; there is no
  app-owned `svelte.config.js` in this repository.
- Kit requires Node 22.17+, Vite 8.0.12+, Svelte 5.57.1+, and TypeScript 6 or 7.1+. The stable TypeScript 7.0.2 remains outside
  that peer range.
- `kit.paths.origin`, when set, is compiled into the build as the origin
  Kit's CSRF check treats as its own and the origin prerendering uses;
  `event.url` still comes from the request. Unset (the default), the CSRF check
  uses the request's origin and prerendering uses `http://sveltekit-prerender`.
  The example sets it from `ORIGIN` when it builds; the scaffold does not.
- The application alias is `#lib`, declared through package imports; `$lib`
  was removed.
- `browser`, `dev`, `building` and `version` come from `$app/env`;
  `$app/environment` is a deprecated re-export. Environment variables are
  declared in `src/env.ts` with `defineEnvVars` and imported from
  `$app/env/public` and `$app/env/private`.
- The public `$app/paths` exports only `asset`, `resolve` and `match`. Adapter
  code that needs the base path or app directory reads Kit's build defines,
  as `internal/adapter/skgo-adapter/reroute.js` does.
- Sync writes the generated `$app/types` and `$app/env` declarations to
  `node_modules/$app/types/`, not `.svelte-kit`. A fresh install has none
  until sync runs, and a fixture that shares another app's `node_modules`
  overwrites that app's route types: give each fixture app its own install
  and run sync before `svelte-check`.
- `transport` is a universal hook. A key Go sends must match the Go codec's
  tag and payload exactly; a key only the browser uses needs no Go half, since
  Kit also passes snapshots and history state through the hook.
- Remote functions remain experimental and require
  `experimental.remoteFunctions`.
- Adapter Vite plugins are split into `pre` and `post`. Kit 3.0.0-next.27 also
  passes the Svelte config to adapter plugin factories and replaces
  `builder.generateManifest` with `builder.generateServerInstance` plus
  `builder.manifest`.
- `$app/manifest` exports build assets and route records, including `page` and
  `endpoint` booleans.
- Endpoint exports include the HTTP `QUERY` method. It is unrelated to a
  SvelteKit remote query.
- Remote form fields expose `dirty()` and `touched()` state.
- A command or form must fulfill every client-requested single-flight update or
  explicitly ignore it. The server returns ignored remote keys as `i`, and the
  next.27 client rejects a response with requested keys left unhandled.
- After internal data-request parameters are removed, Kit 3.0.0 rejects any
  remaining query parameter beginning with `x-sveltekit-` with HTTP 400 before
  it runs hooks or resolves a route.
- `builder.generateServerInstance` now writes a `server` object made by
  `create_server`. `Server` is deprecated; the generated instance still exposes
  `init` and `respond`.

When the dependency pin advances, update the verified version and this list
only for facts verified in that source or the official release notes.

Verified 3.1.0 changes: endpoint server tracing creates `sveltekit.endpoint`;
CSP quotes `report-sha256`, `report-sha384`, and `report-sha512`. Prerender MIME
extensions come from generated files. Kit sync compares physical generated-file
contents before rewriting; the browser inherits iframe focus and service-worker
deployment recovery fixes. The exact declared-Inputs queue correction remained
required and was qualified against 3.1.0.

Verified 3.1.1 changes: a malformed request pathname that `reroute` rewrites to
a valid one answers 400 instead of throwing; remote form submissions are grouped in one
pass instead of `getAll` per field; `query.batch` batches are keyed by the
function object rather than its id; the dev server reuses the original `fetch`
across reloads; client-side route resolution prefixes `url.origin` so a `//`
pathname cannot load another origin's code; service-worker env injection keeps
sourcemaps; server-only remote modules in `server` directories report a
dedicated build error. The declared-Inputs queue source is byte-identical to
3.1.0 and the same correction is qualified against 3.1.1.

Verified 3.2.0 changes: the development server logs clickable remote-function
invocations; `resolve` rejects URL inputs; missing-route data requests answer
JSON; relative data-request paths follow the page URL with `paths.relative`;
malformed empty-offset binary remote forms answer 400; and route/params are
present in hydration's `afterNavigate`. Its postbuild queue source is byte-for-byte
unchanged from 3.1.1, so the existing bounded declared-Inputs correction remains
applicable under 3.2.0's distinct exact patch identity.

Verified 3.3.0 and 3.3.1 changes: Kit can surface Vite's DevTools dock in
development; build environment variables are read after adapter Vite config
hooks; CSS minification respects an explicit `build.cssMinify`; and remote
function values awaited inside a server `load` stay out of the serialized page.

Verified 3.2.1 changes: finite documents use UTF-8 ETags and skip hashing
when a custom tag, a no-store policy or a nonce makes it redundant.

Verified 3.4.0 changes: adapters may opt out of Kit's Node preview server with
`vite.customPreview`; remote-call spans include the source file; all remote
function kinds enforce their HTTP method; and the queue source is byte-for-byte
the same stock source as 3.2.0, so the bounded declared-Inputs correction
remains applicable under 3.4.0's distinct exact patch identity.

Verified 3.4.1 changes: text/ping requests receive origin checks; negotiated
GET/HEAD responses include Vary: Accept after application headers; malformed remote refresh lists are rejected rather than
silently ignored; binary form parsing rejects excessive sparse-array gaps and
non-canonical or non-array indexes; remote modules load outside the request
store. The declared-Inputs queue source remains byte-identical to 3.4.0, so the
same correction applies under 3.4.1's distinct exact patch identity.

Kit 3.4.1 emits a negative lookahead for a required parameter followed by a
literal separator and another parameter. Go translates it in compileKitRoute.
Kit method errors at runtime carry status 405 inside a 200 response.

Verified 3.5.x changes: Kit 3.5.0 supports TypeScript 7.1+ and tsrs; 3.5.1 fixes content types for dev `read` assets; 3.5.2 handles early streamed-data rejections during client hydration and navigation. Go must also attach the rejection handler in its inline defer property. The stock prerender queue hash is unchanged from 3.4.1.

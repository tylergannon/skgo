---
name: skgo
description: Build and maintain SvelteKit 3 applications served by Go with skgo. Use for Go remote functions, server loads, route handlers, server composition, generation, development, and deployment. Do not use for ordinary SvelteKit apps whose server runs in JavaScript.
---

# skgo

Build the app as SvelteKit engineers and Go engineers expect: SvelteKit owns the
frontend contract; Go owns all server behavior and the production process.

## Frontend tooling

**VitePlus (`vp`) owns the frontend tool environment.** SKGO declares the
supported pins and a minimum VitePlus version; `vp` resolves and runs the
corresponding package manager. Use
`vp install`, `vp build`, `vp run`, `vp exec` and `vp dlx` from the project
containing those declarations. Do not invoke ambient `pnpm`, install or select
its version manually, use mise to select pnpm, or tell developers to reconcile
pnpm versions. A conflicting recipe, test prerequisite or older instruction is
a defect to correct, not permission to bypass `vp`. Internal SKGO code may use
the executable that `vp` resolved; that is not a developer-facing alternative.

## Orient first

Read the app's `README.md`, selected build file (`mise.toml`, `Justfile`, or
`scripts/env.sh`), `web/vite.config.ts`, root `server.go`, and the nearest
working route before changing it. Check the exact skgo and
SvelteKit versions in `go.mod` and `web/package.json`; pre-1.0 skgo follows a
pinned SvelteKit 3 version, so do not substitute behavior remembered from
Kit 2 or a different Kit 3 build.

## Keep the ownership boundary clear

- Write pages, layouts, components, navigation, and browser interaction as
  ordinary SvelteKit and Svelte.
- Write every query, command, form, live query, batch query, server load, and
  `+server.ts` handler in Go beside the route or library that uses it.
- Do not implement application I/O in TypeScript. Generated TypeScript server
  bodies throw intentionally in production; development replaces them with Go
  callbacks. They give Kit the declarations and manifests its own client needs.
- Use `net/http`, `context.Context`, and normal Go packages for server work.
  Reach request state through `skgo.EventFrom(ctx)`.

## Author through Go, consume through Kit

Declare remote functions with `skgo.Query`, `skgo.Command`, `skgo.Form`,
`skgo.LiveQuery`, `skgo.BatchQuery`, or `skgo.Prerender` in a `*.remote.go`
file. Keep exported wire types JSON-shaped and give fields explicit JSON tags.
Let generation project those types and codecs; do not hand-maintain a parallel
TypeScript type.

Import the generated sibling `.remote` module from Svelte and use Kit's native
client API, including `.updates(...)`. When refresh policy belongs to the
server, use the typed Go refresh and reconnect helpers instead of string IDs.

## Call a Form from Go

For a Form whose fields are flat scalars (including `polytype.Optional[T]`
scalars) and whose result is made of scalars, generation also writes an
importable Go package at `<bindings>/client` with one typed method per
supported Form. Forms with files or nested data keep their browser and server
bindings but get no Go client method.

```go
forms := client.Client{FormClient: skgo.FormClient{BaseURL: "http://127.0.0.1:8080"}}
result, err := forms.Submit(ctx, optional.Input{Name: "Ada"})
```

To reach the server over a Unix socket, give `FormClient.HTTPClient` a
transport that dials the socket. `BaseURL` can then name any `http://` host,
such as `http://skgo`:

```go
transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", socketPath)
}}
forms := client.Client{FormClient: skgo.FormClient{
	BaseURL: "http://skgo", HTTPClient: &http.Client{Transport: transport},
}}
```

A call returns the declared result, `*skgo.Invalid` for field issues,
`*skgo.HTTPError` for a server error envelope, or the transport error. The
caller's context cancels the request. Each submission is one POST: redirects,
including 307 and 308, come back as errors and are never replayed. The
example's `cmd/form-client` is a working caller.

## Loads and routes

Server loads live in `page.server.go` and `layout.server.go`. HTTP routes live
in `server.go` and are ordinary `http.Handler` functions. Keep the generated
Kit stubs beside them; their failure is what prevents JavaScript from silently
becoming a second server implementation.

Universal loads stay in `+page.ts` and `+layout.ts` and receive the Go load's
result as `data`. They run wherever Kit runs them: native Vite/Kit during
development rendering, a pooled goja runtime during production server
rendering, the browser on client navigation, and Kit's build in Node for a
prerendered page. Keep them free of application I/O and use the `fetch` Kit
passes them; the production renderer has no Node built-ins or global `fetch`.

## Generate and compose

Use the build gesture in the project's README. It installs the frontend, runs
`go generate`, builds through Vite+, and links the binary. Files
marked generated are outputs, not authoring surfaces.

The root server composition should mount one production stack in Kit's dispatch
order: request hook, loads, remotes, endpoints, then pages/static assets. Build
SSR with the generated manifest and the same load and remote registries that
answer browser requests. Reuse that composition from tests and the binary.

For development, provide one exported `NewDevelopmentHandler(fs.FS, string,
*skgo.NativeDevelopment) (http.Handler, error)` that shares production setup and
calls `development.NewSSR` and `development.NewStaticHandler`. A nil development
value selects their production implementations. Kit owns development routing,
rendering and data/action orchestration; generated callbacks delegate application
loads, actions, remotes, endpoints and hooks to Go over private Unix sockets.
The Go coordinator owns the public listener. Use ordinary `go tool skgo dev`.

For tracing, turn on Kit's `tracing.server` option in `web/vite.config.ts` and
install the global OpenTelemetry tracer provider and propagator from the shared
`newHandler` setup, since development never runs `main`. Go emits Kit's spans
in production; annotate them through `Event.Tracing`. In development Kit's
framework spans come from Node and need a Node provider preloaded outside
`src/`. Do not add `src/instrumentation.server.*`: skgo's adapter does not
declare instrumentation support, so Kit refuses it.

Development currently requires exactly Go 1.27.5 on macOS ARM64 or Linux AMD64,
Node `^22.18.0 || ^24.11.0 || >=26.0.0` and VitePlus 1.10.0 or newer. The Go host builds
without cgo. Compatible Go edits update the host; changes classified as requiring
a full rebuild replace it and may reset Go state. A compatible edit the native
loader rejects with an error, such as a relocation failure, takes the same
replacement path: `skgo dev` prints `rebuilding revision N after
install admission` with the loader's error, keeps the previous application
serving until the replacement starts, and continues with later edits.
Do not promise browser draft preservation or complete development
browser qualification. Direct SSR socket subfetch response cookies are not
automatically relayed to Kit's pending cookies or the outer page response;
verify authentication in both modes. See the repository README's development
section for the current evidence boundary.

## Preserve Kit's invariants

- The app's public origin is fixed at frontend build time and checked again by
  Go for non-GET remote calls. Change the single `ORIGIN` in the selected build
  file and rebuild both halves together.
- Keep SvelteKit route syntax and path identity intact, including `[params]`,
  `[...rest]`, route groups, and `#lib` imports.
- A query may read request state but not mutate cookies. Commands and forms may
  mutate it.
- Respect per-argument query identity. Refresh exactly the typed query instances
  the command is allowed to refresh, and bound client-requested refreshes.
- Preserve `ssr = false`, `csr = false`, prerender, errors, redirects, and
  transport hooks as Kit defines them; skgo mirrors Kit rather than inventing
  parallel semantics. A page whose branch has Go server loads can be
  prerendered: Kit's build calls those loads through the generated prerender
  service, and `skgo.Entries` in `page.server.go` or `server.go` lists dynamic
  entries from Go. Generation refuses a prerendered page that has Go form
  actions. Kit throws when an ordinary `query`, `query.batch` or `query.live`
  is called during the prerender render; data the prerendered document needs
  comes from Go loads or `skgo.Prerender`, whose `Inputs` lists extra arguments and whose `Dynamic`
  and `Validate` options generation refuses.
- A `skgo.Transported` marker in `src/hooks.go` makes `skgo generate` write
  `src/transport.ts`. Declare the hook in `src/hooks.ts` as
  `export const transport = { ... } satisfies Transport`, importing `Transport`
  from `./transport`; Kit's own `Transport` annotation fails `skgo check`.
- Classic page actions are Go declarations in `page.server.go`; use the
  example app's actions routes as the reference. Remote function signatures
  cannot use pointer, map or interface types; use value types, named structs,
  or `polytype.Nullable`.

## Verify the real boundary

Run `go tool skgo check`, the project's frontend build and `go test ./...`.
`skgo check` is read-only and covers Go build, vet, Staticcheck, `goimports`,
skgo's analyzers, generation, VitePlus lint/format and `svelte-check`; it needs
`goimports` and `staticcheck` on `PATH`, and a missing tool fails the check. For
an `SKGO001`–`SKGO008` diagnostic, read `go tool skgo advice <code>` before
changing code. `go tool skgo mcp` serves the same check and advice as MCP
tools.

Then exercise the running binary in the relevant mode. For server-rendered
behavior, inspect the initial document or run with JavaScript disabled so a
client-side fallback cannot impersonate success. For an endpoint or remote function, confirm the Go
handler answered and that the generated throwing stub could not have done so.

Use the repository's [example app](https://github.com/tylergannon/skgo/tree/main/example)
as the working reference. Its front page maps each supported capability to a
route, and its Go and browser tests state the currently demonstrated boundary.

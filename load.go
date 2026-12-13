// Server loads: the Go side of SvelteKit's `+page.server.ts` and
// `+layout.server.ts`.
//
// Kit's client asks for `${base}/<route>/__data.json` once per navigation — it
// is the only endpoint it calls on its own initiative — and Go answers it.
// The generated `+page.server.ts` load calls Go during Kit's prerender build;
// at request time Kit reads the export to know the route has server data.

package skgo

import (
	"context"
	"errors"
	"fmt"
	"go.opentelemetry.io/otel/attribute"
	"log"
	"net/http"
	"net/url"
	"runtime/debug"
	"sort"
	"strings"
)

// Load declares fn as a SvelteKit server load. Write it beside the function, in
// a file named `page.server.go` or `layout.server.go` in the route's own
// directory:
//
//	func load(event PageRequestEvent) (Data, error) { ... }
//
//	var _ = skgo.Load(load)
//
// `skgo generate` emits the `+page.server.ts` or `+layout.server.ts` kit
// compiles — the file name says which — and the Go registration that answers
// the route's `__data.json`. PageRequestEvent and LayoutRequestEvent are the generated aliases with
// RouteParams and LayoutParams respectively; both bind the application Locals.
//
// Out must be a struct: kit requires a load to return a plain object, and
// refuses anything else.
func Load[P, L, Out any](fn func(RequestEvent[P, L]) (Out, error)) Marker { _ = fn; return Marker{} }

// ServerLoad is one registered server load. Generated code builds these with
// NewLoad; application code declares the functions and marks them with Load.
type ServerLoad struct {
	// module is the vite-root-relative path of the `+*.server.ts` kit
	// compiled, e.g. "src/routes/account/+layout.server.ts". It is the key kit
	// itself records for the node, and so the key the manifest joins on.
	module   string
	source   string
	run      func(ctx context.Context) (any, error)
	matchers map[string]ParamMatcher
}

// Module is the vite-root-relative path of the `+*.server.ts` this load
// answers for.
func (l *ServerLoad) Module() string { return l.module }

// LoadSpec is one generated load registration. `skgo generate` writes these;
// an application declares its loads with Load and writes none of this by hand.
type LoadSpec struct {
	// Source is the authored Go load declaration as a Vite-root-relative file:line.
	// Development diagnostics use it when a returned error has no Go stack.
	Source string
	// Module is the vite-root-relative path of the `+*.server.ts` kit
	// compiled, which is the key kit itself records for the node.
	Module string
	// Run is the generated closure that calls the app's load.
	//
	// It answers with the load's own Go value rather than a devalue tree, and
	// that is the one place a generated encoder does not appear. A load's
	// result may hold a skgo.Deferred — kit lets a promise sit anywhere in the
	// object a load returns, and each one becomes a chunk on the response as
	// it settles — and there is no Go type polytype could project to
	// `Promise<T>`, so nothing it could generate would describe the shape.
	// The value is encoded where a promise can still be recognised: the
	// serializer in data.go, which is also the only place the app's transport
	// hook is known.
	Run func(ctx context.Context) (any, error)
	// Matchers are the app's Go parameter matchers, emitted by generation.
	Matchers map[string]ParamMatcher
}

// NewServerLoad builds a load registration from a generated spec.
func NewServerLoad(spec LoadSpec) *ServerLoad {
	if spec.Run == nil {
		panic("skgo: the generated registration for " + spec.Module + " has no Run closure")
	}
	return &ServerLoad{module: spec.Module, source: spec.Source, run: spec.Run, matchers: spec.Matchers}
}

// LoadConfig describes the app whose loads a registry answers. Manifest.LoadConfig
// fills AppDir, Base, Version, TrustedOrigins, Nodes, LoadModules, Prerendered
// and Routes. The caller supplies Origin, Transport, HandleError and Matchers.
type LoadConfig struct {
	// AppDir is kit's appDir; empty means "_app".
	AppDir string
	// Base is kit's paths.base, without a trailing slash.
	Base string
	// Version, when non-empty, is sent as the `x-sveltekit-version` response
	// header. It must equal the version baked into the client — a different
	// value makes the client believe a new deployment has landed and reload —
	// so leave it empty whenever the client did not come from this build.
	Version string
	// Origin is the app's configured origin. A load's `depends("/some/path")`
	// is resolved against it, exactly as kit resolves it against the request
	// URL, so that the identifier the client matches on is the same one.
	Origin string
	// TrustedOrigins are the extra origins Kit permits for form-shaped page
	// submissions. They follow the same CSRF rule as endpoint submissions.
	TrustedOrigins []string
	// Transport is the app's `transport` hook: the Go half of the encode/decode
	// pairs `src/hooks.ts` declares. It is optional; without it a custom type
	// goes out as whatever encoding/json makes of it, which is a plain object
	// with no methods on the other side. See the Transport type.
	Transport Transport
	// HandleError is the app's `handleError` hook: the one place it decides
	// what a failed load's visitor is told beyond status and message. The loads
	// registry owns it because it answers the error on `__data.json`; the page
	// renderer reads the same hook from this registry when the same load fails
	// while rendering a document. It is optional; see the HandleError type.
	HandleError HandleError
	// OnPanic is called when a load panics, with the load's `+*.server.ts`
	// module, the recovered value, and the stack. The client is told nothing
	// but an opaque 500, so this is the only record the panic leaves; leaving
	// it nil logs the same three things to the standard logger, because a
	// panicking handler that reports nowhere is a bug that cannot be found.
	//
	// The `handle` hook has its own OnPanic, on HandleConfig: it is not a load
	// concern and does not run through this registry. See Handle.
	OnPanic func(id string, value any, stack []byte)
	// Matchers contains the app route matchers, including routes without loads.
	Matchers map[string]ParamMatcher
	// Nodes and Routes come from the manifest.
	Nodes       []string
	LoadModules []string
	Prerendered []string
	Routes      []ManifestRoute

	// manifest reports that this config came from a build manifest, which is
	// what makes the drift check meaningful.
	manifest bool
}

// LoadConfig derives a load-registry configuration from a build manifest.
func (m Manifest) LoadConfig(origin string) LoadConfig {
	return LoadConfig{
		AppDir:         m.AppDir,
		Base:           m.Base,
		Version:        m.Version,
		Origin:         origin,
		TrustedOrigins: m.TrustedOrigins,
		Nodes:          m.Nodes,
		LoadModules:    m.Loads,
		Prerendered:    m.Prerendered,
		Routes:         m.Routes,
		manifest:       true,
	}
}

// Loads is a registry of server loads and the http.Handler that answers
// `__data.json`.
type Loads struct {
	cfg    LoadConfig
	base   string
	origin *url.URL

	// byModule is every registered load, keyed by its `+*.server.ts` path.
	byModule    map[string]*ServerLoad
	prerendered map[string]bool
	// nodes maps a kit node index to the load that answers it, nil when the
	// node has no server file.
	nodes []*ServerLoad
	// routes is the route table, in manifest order.
	routes   []*dataRoute
	matchers map[string]ParamMatcher
}

// dataRoute is one page route: what to match, what to name the captures, and
// which load answers each slot of the branch.
type dataRoute struct {
	trailingSlash string
	id            string
	pattern       *kitRoute
	params        []ManifestParam
	// branch is `[...layouts, leaf]`; an entry is nil when that node has no
	// server load, which is what the client is told with a `null` node.
	branch []*ServerLoad
	// nodes is the same branch as node indices into the manifest's node table.
	// A document render needs them: they are what the boot script's
	// `node_ids` carries and what the SSR bundle looks its components up by.
	nodes []int
	// errors is the `+error.svelte` declared at each layout depth, or -1. It
	// is one shorter than nodes, because a leaf declares no error page of its
	// own, and it is what the renderer walks outward when a load fails.
	errors []int
	// hasPage is false for a route that is an endpoint and nothing else. Kit
	// answers `__data.json` on one of those with a bare 404.
	hasPage     bool
	hasEndpoint bool
}

// NewLoads builds a registry. Every load the built frontend declares must be
// registered and no other, for the same reason a remote function must: kit
// decides whether its client asks for `__data.json` from the modules it
// compiled, so a disagreement is a page whose data nobody answers.
func NewLoads(cfg LoadConfig, loads ...*ServerLoad) (*Loads, error) {
	if cfg.AppDir == "" {
		cfg.AppDir = "_app"
	}
	base := strings.TrimSuffix(cfg.Base, "/")
	if base != "" && !strings.HasPrefix(base, "/") {
		base = "/" + base
	}
	cfg.Base = base

	ls := &Loads{cfg: cfg, base: base, byModule: make(map[string]*ServerLoad, len(loads)), prerendered: map[string]bool{}, matchers: map[string]ParamMatcher{}}
	for name, matcher := range cfg.Matchers {
		ls.matchers[name] = matcher
	}
	for _, path := range cfg.Prerendered {
		ls.prerendered[path] = true
	}

	if cfg.Origin != "" {
		origin, err := url.Parse(cfg.Origin)
		if err != nil {
			return nil, fmt.Errorf("skgo: unusable origin %q: %w", cfg.Origin, err)
		}
		ls.origin = origin
	}

	for _, load := range loads {
		if load == nil {
			return nil, errors.New("skgo: nil server load")
		}
		if existing, dup := ls.byModule[load.module]; dup {
			_ = existing
			return nil, fmt.Errorf("skgo: two server loads claim %s", load.module)
		}
		ls.byModule[load.module] = load
		for name, matcher := range load.matchers {
			ls.matchers[name] = matcher
		}
	}

	if err := validateRouteMatchers(cfg.Routes, ls.matchers); err != nil {
		return nil, err
	}
	var err error
	ls.nodes, ls.routes, err = loadRouting(cfg, ls.byModule)
	if err != nil {
		return nil, err
	}

	if err := ls.checkDrift(); err != nil {
		return nil, err
	}
	return ls, nil
}

func loadRouting(cfg LoadConfig, byModule map[string]*ServerLoad) ([]*ServerLoad, []*dataRoute, error) {
	nodes := make([]*ServerLoad, len(cfg.Nodes))
	for i, module := range cfg.Nodes {
		if module != "" {
			nodes[i] = byModule[module]
		}
	}
	var routes []*dataRoute
	for _, route := range cfg.Routes {
		re, err := compileKitRoute(route.Pattern)
		if err != nil {
			return nil, nil, fmt.Errorf("skgo: route %s has an unusable pattern %q: %w", route.ID, route.Pattern, err)
		}
		dr := &dataRoute{trailingSlash: route.TrailingSlash, id: route.ID, pattern: re, params: route.Params, hasPage: route.Page != nil, hasEndpoint: route.Endpoint != nil, errors: route.Page.ErrorPages()}
		for _, index := range route.Page.Branch() {
			dr.nodes = append(dr.nodes, index)
			if index < 0 || index >= len(nodes) {
				dr.branch = append(dr.branch, nil)
				continue
			}
			dr.branch = append(dr.branch, nodes[index])
		}
		routes = append(routes, dr)
	}
	return nodes, routes, nil
}

// checkDrift refuses to build a registry whose loads are not the ones the built
// frontend declares.
func (ls *Loads) checkDrift() error {
	if !ls.cfg.manifest {
		return nil
	}

	built := map[string]bool{}
	modules := ls.cfg.LoadModules
	if modules == nil {
		modules = ls.cfg.Nodes
	}
	for _, module := range modules {
		if module != "" {
			built[module] = true
		}
	}

	var missing, extra []string
	for module := range built {
		if _, ok := ls.byModule[module]; !ok {
			missing = append(missing, module)
		}
	}
	for module := range ls.byModule {
		if !built[module] {
			extra = append(extra, module)
		}
	}
	if len(missing) == 0 && len(extra) == 0 {
		return nil
	}
	sort.Strings(missing)
	sort.Strings(extra)

	msg := "skgo: the built frontend and this binary disagree about the server loads."
	if len(missing) > 0 {
		msg += "\n  the frontend has a server load for, but this binary does not answer: " + strings.Join(missing, ", ")
	}
	if len(extra) > 0 {
		msg += "\n  this binary answers, but the frontend has no server load for: " + strings.Join(extra, ", ")
	}
	msg += "\n  run `go generate ./...` and rebuild the frontend, then rebuild this binary."
	return errors.New(msg)
}

// match finds the route that serves routePath, which is the pathname with the
// data suffix already stripped and the configured base already removed.
func (ls *Loads) match(routePath string) (*dataRoute, map[string]string, bool) {
	route, raw, _, ok := ls.matchValues(routePath)
	return route, raw, ok
}

// matchRequest reuses the boundary's accepted route conversion. The same
// request never re-runs application matchers as it enters a registry.
func (ls *Loads) matchRequest(r *http.Request, path string) (*dataRoute, map[string]string, map[string]any, bool) {
	if state := hookStateOf(r.Context()); state != nil && state.routing {
		for _, route := range ls.routes {
			if route.id == state.routeID {
				return route, state.params, state.converted, true
			}
		}
		return nil, nil, nil, false
	}
	return ls.matchValues(path)
}

func (ls *Loads) matchValues(routePath string) (*dataRoute, map[string]string, map[string]any, bool) {
	for _, route := range ls.routes {
		loc := route.pattern.FindStringSubmatchIndex(routePath)
		if loc == nil {
			continue
		}
		params, converted, ok := execMatchedParams(routePath, loc, route.params, ls.matchers)
		if !ok {
			continue
		}
		return route, params, converted, true
	}
	return nil, nil, nil, false
}

// execParams names captures for the existing string-parameter consumers.
// Loads use execMatchedParams with the generated Go matchers instead.
//
// It works from submatch *indexes* rather than strings because JavaScript
// distinguishes a group that did not participate (`undefined`) from one that
// matched nothing (`”`), and Go's FindStringSubmatch collapses both to "".
func execParams(path string, loc []int, params []ManifestParam) (map[string]string, bool) {
	raw, _, ok := execMatchedParams(path, loc, params, nil)
	return raw, ok
}

func execMatchedParams(path string, loc []int, params []ManifestParam, matchers map[string]ParamMatcher) (map[string]string, map[string]any, bool) {
	result := map[string]string{}
	converted := map[string]any{}

	// group i is capture i+1 of the pattern, which is values[i] in kit.
	count := len(loc)/2 - 1
	defined := func(i int) bool { return i >= 0 && i < count && loc[2*(i+1)] >= 0 }
	value := func(i int) string {
		if !defined(i) {
			return ""
		}
		return path[loc[2*(i+1)]:loc[2*(i+1)+1]]
	}
	// kit's `next_value &&` tests are truthiness, so an empty match is falsy.
	truthy := func(i int) bool { return defined(i) && value(i) != "" }

	needingMatch := 0
	for i := 0; i < count; i++ {
		if defined(i) {
			needingMatch++
		}
	}

	buffered := 0
	for i := 0; i < len(params); i++ {
		param := params[i]
		idx := i - buffered
		got, raw := defined(idx), value(idx)

		// In the `[[a=b]]/.../[...rest]` case, roll the values skipped by
		// unmatched optional parameters into the rest parameter.
		if param.Chained && param.Rest && buffered > 0 {
			var parts []string
			for j := i - buffered; j <= i; j++ {
				if truthy(j) {
					parts = append(parts, value(j))
				}
			}
			got, raw = true, strings.Join(parts, "/")
			buffered = 0
		}

		if !got {
			if !param.Rest {
				continue
			}
			raw = ""
		}

		decoded, err := url.PathUnescape(raw)
		if err != nil {
			decoded = raw
		}
		if param.Matcher != "" && matchers != nil {
			matcher := matchers[param.Matcher]
			if matcher == nil {
				return nil, nil, false
			}
			parsed, accepted := matcher(decoded)
			if !accepted {
				if param.Optional && param.Chained {
					buffered++
					continue
				}
				return nil, nil, false
			}
			converted[param.Name] = parsed
		} else {
			converted[param.Name] = decoded
		}
		result[param.Name] = decoded

		hasNext := i+1 < len(params)
		if hasNext {
			next := params[i+1]
			if !next.Rest && next.Optional && truthy(i+1) && param.Chained {
				buffered = 0
			}
		}
		if !hasNext && !truthy(i+1) && len(result) == needingMatch {
			buffered = 0
		}
	}

	if buffered > 0 {
		return nil, nil, false
	}
	return result, converted, true
}

// runLoad runs one load, turning a panic into the error the branch already
// knows how to answer.
//
// A load is ordinary Go and one of them will panic. It matters more here than
// on a remote call: loads run on their own goroutines, one per node of the
// branch, and an unrecovered panic on a goroutine is not a reset connection
// but a dead process, taking every other visitor with it. Kit answers an
// unexpected throw from a load with the same opaque 500 it gives any
// unexpected error, and so does this.
func (ls *Loads) runLoad(ctx context.Context, load *ServerLoad) (v any, err error) {
	nodeType := "page"
	if strings.Contains(load.module, "+layout.server.") {
		nodeType = "layout"
	}
	ctx, span := traceOperation(ctx, "sveltekit.load", attribute.String("sveltekit.load.node_id", load.module), attribute.String("sveltekit.load.node_type", nodeType), attribute.String("sveltekit.load.environment", "server"), attribute.String("http.route", traceRoute(ctx)))
	if event := EventFrom(ctx); event != nil {
		ctx = withEvent(ctx, event)
	}
	defer func() {
		value := recover()
		if value != nil {
			tracePanic(span, "sveltekit.load", value)
		} else {
			traceError(span, "sveltekit.load", err)
		}
		span.End()
		var stack []byte
		if value != nil {
			stack = debug.Stack()
		}
		err = ls.recovered(load.module, value, err)
		if ctx.Value(devRendererKey{}) != nil {
			if value != nil {
				err = fmt.Errorf("%v", value)
			}
			if err != nil {
				err = &developmentLoadError{err: err, source: load.source, stack: string(stack)}
			}
		}
	}()
	return load.run(ctx)
}

// recovered reports a panic and converts it to an error. It is a no-op when
// nothing panicked, so the guards above read as one deferred line.
func (ls *Loads) recovered(id string, value any, err error) error {
	if value == nil {
		return err
	}
	// net/http panics with ErrAbortHandler to abandon a response on purpose.
	// Swallowing it would turn a deliberate abort into a 500 the client reads
	// as a real answer, so it goes back up untouched.
	if value == http.ErrAbortHandler {
		panic(value)
	}

	stack := debug.Stack()
	if ls.cfg.OnPanic != nil {
		ls.cfg.OnPanic(id, value, stack)
	} else {
		log.Printf("skgo: server load %s panicked: %v\n%s", id, value, stack)
	}
	return &HTTPError{Status: 500, Message: "Internal Error"}
}

func validateRouteMatchers(routes []ManifestRoute, matchers map[string]ParamMatcher) error {
	for _, route := range routes {
		for _, param := range route.Params {
			if param.Matcher != "" && matchers[param.Matcher] == nil {
				return fmt.Errorf("skgo: route %s requires matcher %q in the app matcher registry", route.ID, param.Matcher)
			}
		}
	}
	return nil
}

package skgo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// endpointFixture is a two-route app: `/api/thing` is an endpoint and nothing
// else, and `/dual` has both a page and an endpoint — the case where kit decides
// between the two by content negotiation.
func endpointFixture(handlers map[string]http.HandlerFunc, methods, dualMethods []string) EndpointConfig {
	cfg := EndpointConfig{
		AppDir: "_app",
		Origin: "https://example.test",
		Routes: []ManifestRoute{
			{ID: "/api/thing", Pattern: `^\/api\/thing\/?$`, Endpoint: &ManifestEndpoint{Methods: methods}},
			{ID: "/dual", Pattern: `^\/dual\/?$`, Page: &ManifestPage{Layouts: []int{0}, Leaf: 1},
				Endpoint: &ManifestEndpoint{Methods: dualMethods}},
			{ID: "/plain", Pattern: `^\/plain\/?$`, Page: &ManifestPage{Layouts: []int{0}, Leaf: 2}},
		},
		manifest: true,
	}
	_ = handlers
	return cfg
}

func echo(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(name))
	}
}

// pageSentinel stands in for whatever serves pages. Anything that reaches it is
// something the endpoint registry decided not to answer.
func pageSentinel() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("page"))
	})
}

func newEndpoints(t *testing.T, cfg EndpointConfig, eps ...*Endpoint) http.Handler {
	t.Helper()
	es, err := NewEndpoints(cfg, eps...)
	if err != nil {
		t.Fatalf("NewEndpoints: %v", err)
	}
	return es.Intercept(pageSentinel())
}

func request(t *testing.T, h http.Handler, method, target string, header http.Header) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	for k, vs := range header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

// TestAnEndpointRouteNeverGetsThePageHandler is issue #19 in one assertion. The
// bug was not the 405 on POST; it was the 200 on GET, which handed kit's client
// an HTML document where its caller expected an API response.
func TestAnEndpointRouteNeverGetsThePageHandler(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, []string{"GET"}, []string{"GET"}),
		NewEndpoint("/api/thing", "GET", echo("thing")),
		NewEndpoint("/dual", "GET", echo("dual")),
	)

	resp := request(t, h, http.MethodGet, "/api/thing", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := body(t, resp); got != "thing" {
		t.Fatalf("body = %q, want the endpoint's own body", got)
	}
}

func TestPrerenderedCanonicalPathAndSlashAliasBypassWildcardEndpoint(t *testing.T) {
	cfg := EndpointConfig{
		AppDir:      "_app",
		Prerendered: []string{"/old"},
		Routes: []ManifestRoute{{
			ID:       "/[...rest]",
			Pattern:  `^(?:\/([^]*))?\/?$`,
			Params:   []ManifestParam{{Name: "rest", Rest: true, Chained: true}},
			Endpoint: &ManifestEndpoint{Methods: []string{"GET", "*"}},
		}},
		manifest: true,
	}
	var called []string
	es, err := NewEndpoints(cfg,
		NewEndpoint("/[...rest]", "GET", func(w http.ResponseWriter, r *http.Request) {
			called = append(called, r.URL.Path)
			_, _ = w.Write([]byte("dynamic route"))
		}),
		NewEndpoint("/[...rest]", "*", func(w http.ResponseWriter, r *http.Request) {
			called = append(called, r.URL.Path)
			_, _ = w.Write([]byte("dynamic fallback"))
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	h := es.Intercept(newPrerenderedHandler(t))
	want := `<script>location.href="/target?from=atlas";</script><meta http-equiv="refresh" content="0;url=/target?from=atlas">`

	resp := request(t, h, http.MethodGet, "/old", nil)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Location") != "" || body(t, resp) != want {
		t.Errorf("GET /old: status %d, Location %q, body %q", resp.StatusCode, resp.Header.Get("Location"), body(t, resp))
	}
	resp = request(t, h, http.MethodHead, "/old", nil)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Location") != "" || body(t, resp) != "" {
		t.Errorf("HEAD /old: status %d, Location %q, body %q", resp.StatusCode, resp.Header.Get("Location"), body(t, resp))
	}
	resp = request(t, h, http.MethodGet, "/old/?q=1", nil)
	if resp.StatusCode != http.StatusPermanentRedirect || resp.Header.Get("Location") != "../old?q=1" {
		t.Errorf("GET /old/?q=1: status %d, Location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	for _, method := range []string{http.MethodPost, http.MethodOptions} {
		for _, target := range []string{"/old", "/old/"} {
			resp := request(t, h, method, target, nil)
			if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != "GET, HEAD" {
				t.Errorf("%s %s: status %d Allow %q, want 405 and GET, HEAD", method, target, resp.StatusCode, resp.Header.Get("Allow"))
			}
		}
	}
	if len(called) != 0 {
		t.Fatalf("wildcard route endpoint called for recorded path or slash alias: %v", called)
	}
	resp = request(t, h, http.MethodGet, "/other", nil)
	if resp.StatusCode != http.StatusOK || body(t, resp) != "dynamic route" {
		t.Fatalf("positive control GET /other: status %d body %q", resp.StatusCode, body(t, resp))
	}
	if len(called) != 1 || called[0] != "/other" {
		t.Fatalf("positive control called wildcard route endpoint with %v, want [/other]", called)
	}
}

func TestFullyPrerenderedEndpointsCheckDriftWithoutDynamicDispatch(t *testing.T) {
	cfg := (Manifest{Prerendered: []string{"/snapshot/alpha"}, PrerenderedEndpoints: map[string][]string{"/snapshot/[slug]": {"GET"}}}).EndpointConfig("https://app.test")
	called := 0
	endpoint := NewEndpoint("/snapshot/[slug]", "GET", func(w http.ResponseWriter, r *http.Request) { called++; fmt.Fprint(w, "unexpected dynamic endpoint") })
	es, err := NewEndpoints(cfg, endpoint)
	if err != nil {
		t.Fatal(err)
	}
	handler := es.Intercept(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/snapshot/alpha" {
			fmt.Fprint(w, "literal static endpoint")
			return
		}
		http.NotFound(w, r)
	}))
	for _, fixture := range []struct {
		path   string
		status int
		body   string
	}{
		{"/snapshot/alpha", 200, "literal static endpoint"}, {"/snapshot/unbuilt", 404, "404 page not found\n"},
	} {
		response := request(t, handler, "GET", fixture.path, nil)
		if response.StatusCode != fixture.status || body(t, response) != fixture.body {
			t.Fatalf("%s: %d", fixture.path, response.StatusCode)
		}
	}
	if called != 0 {
		t.Fatalf("prerendered endpoint ran %d times; want zero", called)
	}
	if _, err := NewEndpoints(cfg); err == nil || !strings.Contains(err.Error(), "GET /snapshot/[slug]") {
		t.Fatalf("missing static registration drift: %v", err)
	}
	if _, err := NewEndpoints(cfg, endpoint, NewEndpoint("/snapshot/[slug]", "POST", func(http.ResponseWriter, *http.Request) {})); err == nil || !strings.Contains(err.Error(), "POST /snapshot/[slug]") {
		t.Fatalf("extra static method drift: %v", err)
	}
	if _, err := NewEndpoints(cfg, endpoint, NewEndpoint("/undeclared", "GET", func(http.ResponseWriter, *http.Request) {})); err == nil || !strings.Contains(err.Error(), "GET /undeclared") {
		t.Fatalf("undeclared route drift: %v", err)
	}
}

// Kit answers HEAD with the GET handler when the module exports no HEAD of its
// own (`runtime/server/endpoint.js`), and lists the synthesized HEAD in `Allow`
// (`allowed_methods`).
func TestHeadIsAnsweredByTheGetHandler(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, []string{"GET"}, nil),
		NewEndpoint("/api/thing", "GET", echo("thing")),
	)

	// Over a real connection, not an httptest.ResponseRecorder: kit returns the
	// GET response verbatim and lets the HTTP layer drop the body, and net/http
	// is that layer. A recorder is not, so it would keep the body and this test
	// would be about the recorder.
	server := httptest.NewServer(h)
	defer server.Close()

	resp, err := server.Client().Head(server.URL + "/api/thing")
	if err != nil {
		t.Fatalf("HEAD: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := body(t, resp); got != "" {
		t.Errorf("HEAD returned a body %q", got)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q; HEAD must carry the headers GET would", ct)
	}
}

func TestHeadGetFallbackDoesNotInferContentLength(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, []string{"GET"}, nil), NewEndpoint("/api/thing", "GET", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("case") {
		case "explicit":
			w.Header().Set("Content-Length", "5")
			fmt.Fprint(w, "thing")
		case "early-status":
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "thing")
		case "http-error":
			http.Error(w, "literal failure", http.StatusTeapot)
		default:
			fmt.Fprint(w, "thing")
		}
	}))

	for _, protocol := range []struct {
		name   string
		server func(http.Handler) *httptest.Server
		major  int
	}{
		{"http1", httptest.NewServer, 1},
		{"http2", func(handler http.Handler) *httptest.Server {
			server := httptest.NewUnstartedServer(handler)
			server.EnableHTTP2 = true
			server.StartTLS()
			return server
		}, 2},
	} {
		t.Run(protocol.name, func(t *testing.T) {
			server := protocol.server(h)
			defer server.Close()
			for _, fixture := range []struct {
				name       string
				status     int
				contentLen string
			}{
				{"implicit", http.StatusOK, ""},
				{"explicit", http.StatusOK, "5"},
				{"early-status", http.StatusOK, ""},
				// http.Error explicitly sets the error body's length after
				// deleting existing length metadata, so that explicit value stays.
				{"http-error", http.StatusTeapot, "16"},
			} {
				t.Run(fixture.name, func(t *testing.T) {
					resp, err := server.Client().Head(server.URL + "/api/thing?case=" + fixture.name)
					if err != nil {
						t.Fatalf("HEAD: %v", err)
					}
					defer resp.Body.Close()
					if resp.ProtoMajor != protocol.major {
						t.Fatalf("protocol = %s, want HTTP/%d", resp.Proto, protocol.major)
					}
					if resp.StatusCode != fixture.status {
						t.Errorf("status = %d, want %d", resp.StatusCode, fixture.status)
					}
					if got := resp.Header.Get("Content-Length"); got != fixture.contentLen {
						t.Errorf("Content-Length = %q, want %q", got, fixture.contentLen)
					}
					if _, exists := resp.Header["Content-Length"]; fixture.contentLen == "" && exists {
						t.Errorf("response contains an inferred Content-Length key: %#v", resp.Header["Content-Length"])
					}
					if got := body(t, resp); got != "" {
						t.Errorf("HEAD returned a body %q", got)
					}
					if got := resp.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
						t.Errorf("Content-Type = %q; HEAD must carry the GET response type", got)
					}
				})
			}
		})
	}
}

func TestAnUndeclaredMethodGetsKitsMethodNotAllowed(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, []string{"GET", "PUT"}, nil),
		NewEndpoint("/api/thing", "GET", echo("thing")),
		NewEndpoint("/api/thing", "PUT", echo("put")),
	)

	// Same-origin, because a cross-site DELETE is refused earlier and for a
	// different reason; see TestACrossSiteFormPostIsRefused.
	resp := request(t, h, http.MethodDelete, "/api/thing", http.Header{"Origin": {"https://example.test"}})
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", resp.StatusCode)
	}
	// Kit's order is ENDPOINT_METHODS' order, with the synthesized HEAD last.
	if got := resp.Header.Get("Allow"); got != "GET, PUT, HEAD" {
		t.Errorf("Allow = %q, want %q", got, "GET, PUT, HEAD")
	}
	if got := body(t, resp); got != "DELETE method not allowed" {
		t.Errorf("body = %q, want kit's own text", got)
	}

	// Kit synthesizes nothing for OPTIONS on an endpoint route: a route answers
	// it only if its module exports it, and otherwise it is another 405.
	resp = request(t, h, http.MethodOptions, "/api/thing", nil)
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("OPTIONS: status = %d, want 405", resp.StatusCode)
	}
}

// A `fallback` export answers every method the module does not name, and it
// does so before the 405 — but it never appears in `Allow`, because kit builds
// that header from the method exports alone.
func TestAFallbackAnswersEveryOtherMethod(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, []string{"GET", "*"}, nil),
		NewEndpoint("/api/thing", "GET", echo("get")),
		NewEndpoint("/api/thing", "*", echo("fallback")),
	)

	sameOrigin := http.Header{"Origin": {"https://example.test"}}
	for _, method := range []string{http.MethodDelete, http.MethodPatch, "MOVE"} {
		resp := request(t, h, method, "/api/thing", sameOrigin)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", method, resp.StatusCode)
			continue
		}
		if got := body(t, resp); got != "fallback" {
			t.Errorf("%s: body = %q, want the fallback's", method, got)
		}
	}

	if got := body(t, request(t, h, http.MethodGet, "/api/thing", nil)); got != "get" {
		t.Errorf("GET reached the fallback rather than its own handler: %q", got)
	}
}

// QUERY is one of kit's ENDPOINT_METHODS, and the fallback answers every
// method a route does not declare. Both are ordinary dispatch on the real
// endpoint handler. The generated `+server.js` only tells kit which methods
// exist and would throw if it were ever called, so the handler's own status,
// headers and body are what prove Go answered rather than the stub.
func TestQueryAndTheFallbackReachTheGoHandlers(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, []string{"GET", "QUERY", "*"}, nil),
		NewEndpoint("/api/thing", "GET", echo("get")),
		NewEndpoint("/api/thing", "QUERY", echo("query")),
		NewEndpoint("/api/thing", "*", echo("fallback")),
	)

	resp := request(t, h, "QUERY", "/api/thing", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("QUERY /api/thing: status = %d, want 200", resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("QUERY /api/thing: Content-Type = %q, want the handler's", got)
	}
	if got := body(t, resp); got != "query" {
		t.Errorf("QUERY /api/thing: body = %q, want the QUERY handler's", got)
	}

	// MOVE is no endpoint method at all, and OPTIONS is one this route does not
	// declare: both take the fallback rather than a synthesized reply.
	for _, method := range []string{"MOVE", http.MethodOptions} {
		resp := request(t, h, method, "/api/thing", nil)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s /api/thing: status = %d, want the fallback's 200", method, resp.StatusCode)
			continue
		}
		if got := body(t, resp); got != "fallback" {
			t.Errorf("%s /api/thing: body = %q, want the fallback's", method, got)
		}
	}
}

func TestNegotiatedVaryAfterApplicationHeaders(t *testing.T) {
	for _, tc := range []struct{ method, accept, vary, want string }{
		{"GET", "text/html", "Origin", "Origin, Accept"},
		{"HEAD", "application/json", "Cookie", "Cookie, Accept"},
		{"GET", "application/json", "Origin, ACCEPT", "Origin, ACCEPT"},
		{"GET", "text/html", "*", "*"},
	} {
		reply := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Vary", tc.vary)
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		})
		es, err := NewEndpoints(endpointFixture(nil, nil, []string{"GET"}), NewEndpoint("/dual", "GET", reply))
		if err != nil {
			t.Fatal(err)
		}
		resp := request(t, es.Intercept(reply), tc.method, "/dual", http.Header{"Accept": {tc.accept}})
		if got := strings.Join(resp.Header.Values("Vary"), ", "); got != tc.want || resp.StatusCode != 503 {
			t.Errorf("%s %s: status %d Vary %q, want 503 and %q", tc.method, tc.accept, resp.StatusCode, got, tc.want)
		}
	}
}

// A route with both a `+page` and a `+server` is decided by the Accept header,
// with kit's own preference: `*/*` — a curl, a fetch with no Accept — takes the
// endpoint, and a browser navigation takes the page.
func TestARouteWithBothAPageAndAnEndpointNegotiates(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, nil, []string{"GET"}),
		NewEndpoint("/dual", "GET", echo("endpoint")),
	)

	cases := []struct {
		accept string
		want   string
	}{
		{"", "endpoint"},
		{"*/*", "endpoint"},
		{"application/json", "endpoint"},
		{"text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8", "page"},
		{"text/html", "page"},
	}
	for _, tc := range cases {
		header := http.Header{}
		if tc.accept != "" {
			header.Set("Accept", tc.accept)
		}
		resp := request(t, h, http.MethodGet, "/dual", header)
		if got := body(t, resp); got != tc.want {
			t.Errorf("Accept %q: %q answered, want %q", tc.accept, got, tc.want)
		}
		if got := resp.Header.Get("Vary"); !strings.Contains(got, "Accept") {
			t.Errorf("Accept %q: Vary = %q, want it to name Accept", tc.accept, got)
		}
	}
}

// Kit prefers the page whenever the endpoint cannot handle the GET, HEAD or
// POST in front of it, rather than answering 405 on a route that has a page.
func TestAPageAnswersWhatItsEndpointCannot(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, nil, []string{"POST"}),
		NewEndpoint("/dual", "POST", echo("endpoint")),
	)

	resp := request(t, h, http.MethodGet, "/dual", http.Header{"Accept": {"*/*"}})
	if got := body(t, resp); got != "page" {
		t.Errorf("GET on a POST-only endpoint answered %q, want the page", got)
	}

	// A method no page can answer still reaches the endpoint, and still 405s
	// there rather than falling through to a page that cannot serve it either:
	// kit's "prefer the page" override covers GET, HEAD and POST and nothing
	// else.
	resp = request(t, h, http.MethodDelete, "/dual", http.Header{"Origin": {"https://example.test"}})
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("DELETE on a dual route: status = %d, want 405", resp.StatusCode)
	}
}

// A page route with no endpoint is untouched, and gets no Vary: nothing about
// it depends on Accept.
func TestAPageRouteIsPassedStraightThrough(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, nil, nil))

	resp := request(t, h, http.MethodGet, "/plain", nil)
	if got := body(t, resp); got != "page" {
		t.Errorf("body = %q, want the page", got)
	}
	if got := resp.Header.Get("Vary"); got != "" {
		t.Errorf("Vary = %q on a route with no endpoint", got)
	}
}

// Kit normalizes the trailing slash of every route it matches, before it decides
// whether a page or an endpoint answers, and the redirect is a 308 with a
// relative location so a path prefix the server cannot see survives it.
func TestTheTrailingSlashIsNormalizedBeforeAnythingAnswers(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, []string{"GET"}, nil),
		NewEndpoint("/api/thing", "GET", echo("thing")),
	)

	for _, target := range []string{"/api/thing/", "/plain/"} {
		resp := request(t, h, http.MethodGet, target, nil)
		if resp.StatusCode != http.StatusPermanentRedirect {
			t.Errorf("%s: status = %d, want 308", target, resp.StatusCode)
		}
		if got := resp.Header.Get("Location"); !strings.HasPrefix(got, "../") {
			t.Errorf("%s: Location = %q, want a relative location", target, got)
		}
	}

	// The redirect precedes method resolution, so a method the route does not
	// declare is redirected rather than refused — 308 preserves the method, so
	// the 405 arrives on the next request.
	resp := request(t, h, http.MethodDelete, "/api/thing/", http.Header{"Origin": {"https://example.test"}})
	if resp.StatusCode != http.StatusPermanentRedirect {
		t.Errorf("DELETE on the wrong slash: status = %d, want 308", resp.StatusCode)
	}

	// The query survives, and `/` itself is never redirected.
	resp = request(t, h, http.MethodGet, "/plain/?q=1", nil)
	if got := resp.Header.Get("Location"); got != "../plain?q=1" {
		t.Errorf("Location = %q, want ../plain?q=1", got)
	}
}

func TestABasedRootRedirectCannotTurnAColonIntoAURLScheme(t *testing.T) {
	cfg := EndpointConfig{AppDir: "_app", Base: "/foo:bar", Origin: "https://example.test", Routes: []ManifestRoute{
		{ID: "/", Pattern: `^\/$`, Endpoint: &ManifestEndpoint{Methods: []string{"GET"}}},
	}, manifest: true}
	h := newEndpoints(t, cfg, NewEndpoint("/", "GET", echo("based root")))
	resp := request(t, h, http.MethodGet, "/foo:bar?q=1", nil)
	if resp.StatusCode != http.StatusPermanentRedirect {
		t.Fatalf("status %d, want 308", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != "./foo:bar/?q=1" {
		t.Fatalf("Location %q, want ./foo:bar/?q=1", got)
	}
	resp = request(t, h, http.MethodGet, "/foo:bar/?q=1", nil)
	if resp.StatusCode != http.StatusOK || body(t, resp) != "based root" {
		t.Fatal("redirect target did not reach the Go endpoint")
	}
}

// Kit refuses a form-shaped mutation from another origin before the handler
// runs (`runtime/server/csrf.js`), and it applies that check to endpoints, not
// only to form actions.
func TestACrossSiteFormPostIsRefused(t *testing.T) {
	h := newEndpoints(t, endpointFixture(nil, []string{"POST"}, nil),
		NewEndpoint("/api/thing", "POST", echo("thing")),
	)

	cases := []struct {
		name        string
		origin      string
		contentType string
		want        int
	}{
		{"no origin, form body", "", "application/x-www-form-urlencoded", http.StatusForbidden},
		{"other origin, form body", "https://evil.test", "multipart/form-data", http.StatusForbidden},
		{"other origin, ping", "https://evil.test", "text/ping", http.StatusForbidden},
		{"same origin, ping", "https://example.test", "text/ping", http.StatusOK},
		{"other origin, no content type", "https://evil.test", "", http.StatusForbidden},
		{"own origin, form body", "https://example.test", "application/x-www-form-urlencoded", http.StatusOK},
		// JSON is not a content type a cross-origin <form> can send, so kit
		// leaves it to the endpoint. An API that accepts JSON has CORS to lean
		// on; one that accepts a form does not.
		{"other origin, json body", "https://evil.test", "application/json", http.StatusOK},
	}
	for _, tc := range cases {
		header := http.Header{}
		if tc.origin != "" {
			header.Set("Origin", tc.origin)
		}
		if tc.contentType != "" {
			header.Set("Content-Type", tc.contentType)
		}
		resp := request(t, h, http.MethodPost, "/api/thing", header)
		if resp.StatusCode != tc.want {
			t.Errorf("%s: status = %d, want %d", tc.name, resp.StatusCode, tc.want)
		}
	}

	// The refusal comes before the route is matched at all, so a cross-site
	// mutation never learns which methods the route answers. Refusing it after
	// method resolution would answer this with a 405 and an `Allow` header.
	resp := request(t, h, http.MethodDelete, "/api/thing", nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("cross-site DELETE: status = %d, want 403", resp.StatusCode)
	}
	if got := resp.Header.Get("Allow"); got != "" {
		t.Errorf("a refused cross-site request was told Allow: %q", got)
	}
}

func TestTrustedOriginsUseKitsFormCSRFRule(t *testing.T) {
	cfg := endpointFixture(nil, []string{"POST"}, nil)
	cfg.TrustedOrigins = []string{"https://trusted.test"}
	calls := 0
	h := newEndpoints(t, cfg, NewEndpoint("/api/thing", "POST", func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		origin, contentType string
		status              int
		calls               int
	}{
		{"https://example.test", "application/x-www-form-urlencoded", 204, 1},
		{"https://trusted.test", "multipart/form-data; boundary=fixture", 204, 2},
		{"https://evil.test", "text/plain", 403, 2},
		{"", "application/x-www-form-urlencoded", 403, 2},
		{"https://evil.test", "application/json", 204, 3},
	} {
		resp := request(t, h, http.MethodPost, "/api/thing", http.Header{
			"Origin": {tc.origin}, "Content-Type": {tc.contentType},
		})
		if resp.StatusCode != tc.status || calls != tc.calls {
			t.Errorf("origin %q, type %q: status %d, calls %d; want %d, %d", tc.origin, tc.contentType, resp.StatusCode, calls, tc.status, tc.calls)
		}
	}
}

func TestAnEndpointReachesItsRouteThroughTheEvent(t *testing.T) {
	cfg := EndpointConfig{
		AppDir: "_app",
		Routes: []ManifestRoute{{
			ID:      "/items/[id]",
			Pattern: `^\/items\/([^/]+?)\/?$`,
			Params:  []ManifestParam{{Name: "id"}},
			Endpoint: &ManifestEndpoint{
				Methods: []string{"GET"},
			},
		}},
		manifest: true,
	}

	h := newEndpoints(t, cfg, NewEndpoint("/items/[id]", "GET", func(w http.ResponseWriter, r *http.Request) {
		e := EventFrom(r.Context())
		if e == nil {
			t.Error("the handler got no event")
			return
		}
		_, _ = w.Write([]byte(e.RouteID() + " " + e.Param("id")))
	}))

	if got := body(t, request(t, h, http.MethodGet, "/items/42", nil)); got != "/items/[id] 42" {
		t.Errorf("the handler saw %q", got)
	}
}

// A server route writes its own response, so the event's setters refuse rather
// than accept something nothing would ever apply.
func TestAnEndpointsEventRefusesToWrite(t *testing.T) {
	cfg := endpointFixture(nil, []string{"GET"}, nil)
	h := newEndpoints(t, cfg, NewEndpoint("/api/thing", "GET", func(w http.ResponseWriter, r *http.Request) {
		e := EventFrom(r.Context())
		if err := e.SetCookie("a", "b", CookieOptions{}); err == nil {
			t.Error("SetCookie was accepted from a server route")
		}
		if err := e.SetHeader("x-thing", "1"); err == nil {
			t.Error("SetHeader was accepted from a server route")
		}
		// The ordinary Go way still works, and is the only way.
		http.SetCookie(w, &http.Cookie{Name: "a", Value: "b"})
	}))

	resp := request(t, h, http.MethodGet, "/api/thing", nil)
	if got := resp.Header.Get("Set-Cookie"); !strings.HasPrefix(got, "a=b") {
		t.Errorf("Set-Cookie = %q; http.SetCookie must reach the response", got)
	}
}

// A handler will panic one day. On its own goroutine that is a dead process,
// taking every other visitor with it; kit answers an unexpected throw with an
// opaque 500 and so does this.
func TestAPanickingEndpointBecomesA500(t *testing.T) {
	var reported string
	cfg := endpointFixture(nil, []string{"GET"}, nil)
	cfg.OnPanic = func(routeID, method string, value any, stack []byte) {
		reported = method + " " + routeID
	}

	h := newEndpoints(t, cfg, NewEndpoint("/api/thing", "GET", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}))

	resp := request(t, h, http.MethodGet, "/api/thing", nil)
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", resp.StatusCode)
	}
	if reported != "GET /api/thing" {
		t.Errorf("OnPanic was told %q", reported)
	}
	if got := body(t, resp); strings.Contains(got, "boom") {
		t.Errorf("the panic reached the client: %q", got)
	}
}

func TestAPanickingEndpointNegotiatesJSONAndErrorTemplate(t *testing.T) {
	cfg := endpointFixture(nil, []string{"GET"}, nil)
	cfg.ErrorTemplate = `<html><title>Error %sveltekit.status%</title><p>%sveltekit.error.message%</p></html>`
	cfg.OnPanic = func(string, string, any, []byte) {}
	h := newEndpoints(t, cfg, NewEndpoint("/api/thing", "GET", func(http.ResponseWriter, *http.Request) {
		panic("private failure detail")
	}))
	server := httptest.NewServer(h)
	defer server.Close()

	for _, tc := range []struct {
		accept string
		json   bool
	}{
		{accept: "application/json", json: true},
		{accept: "text/html", json: false},
	} {
		req, err := http.NewRequest(http.MethodGet, server.URL+"/api/thing", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Accept", tc.accept)
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusInternalServerError || strings.Contains(string(body), "private failure detail") {
			t.Errorf("Accept %q: status %d, body %q", tc.accept, resp.StatusCode, body)
		}
		if tc.json {
			if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("JSON Content-Type = %q", ct)
			}
			var payload struct {
				Status  int    `json:"status"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(body, &payload); err != nil || payload.Status != 500 || payload.Message != "Internal Error" {
				t.Errorf("JSON fatal response = %q, %v", body, err)
			}
		} else {
			if ct := resp.Header.Get("Content-Type"); ct != "text/html; charset=utf-8" {
				t.Errorf("HTML Content-Type = %q", ct)
			}
			if got := string(body); got != `<html><title>Error 500</title><p>Internal Error</p></html>` {
				t.Errorf("HTML fatal response = %q", got)
			}
		}
	}
}

func TestEndpointFlushReachesClientBeforeTheLastChunk(t *testing.T) {
	finish := make(chan struct{})
	var release sync.Once
	releaseLastChunk := func() { release.Do(func() { close(finish) }) }
	h := newEndpoints(t, endpointFixture(nil, []string{"GET"}, nil),
		NewEndpoint("/api/thing", "GET", func(w http.ResponseWriter, r *http.Request) {
			flusher, ok := w.(http.Flusher)
			if !ok {
				t.Error("endpoint writer does not support flush")
				return
			}
			w.Header().Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, "first\n")
			flusher.Flush()
			<-finish
			_, _ = io.WriteString(w, "last\n")
		}))
	server := httptest.NewServer(h)
	defer server.Close()
	defer releaseLastChunk()
	first := make(chan string, 1)
	remaining := make(chan string, 1)
	go func() {
		client := server.Client()
		client.Timeout = 5 * time.Second
		resp, err := client.Get(server.URL + "/api/thing")
		if err != nil {
			first <- err.Error()
			return
		}
		defer resp.Body.Close()
		chunk := make([]byte, len("first\n"))
		if _, err := io.ReadFull(resp.Body, chunk); err != nil {
			first <- err.Error()
			return
		}
		first <- string(chunk)
		rest, err := io.ReadAll(resp.Body)
		if err != nil {
			remaining <- err.Error()
			return
		}
		remaining <- string(rest)
	}()
	select {
	case got := <-first:
		if got != "first\n" {
			t.Errorf("first chunk = %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the client did not receive the first chunk while the last was held")
	}
	releaseLastChunk()
	select {
	case got := <-remaining:
		if got != "last\n" {
			t.Errorf("remaining chunk = %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the client did not receive the last chunk")
	}
}

// The registry refuses a frontend it cannot serve, for the same reason the
// remote and load registries do: a route kit compiled a `+server.ts` for and Go
// does not answer is a route that answers nothing.
func TestTheRegistryRefusesAFrontendItCannotServe(t *testing.T) {
	cfg := endpointFixture(nil, []string{"GET", "POST"}, nil)

	if _, err := NewEndpoints(cfg, NewEndpoint("/api/thing", "GET", echo("thing"))); err == nil {
		t.Error("a binary that answers only GET accepted a frontend declaring GET and POST")
	} else if !strings.Contains(err.Error(), "POST /api/thing") {
		t.Errorf("the error does not name the missing method: %v", err)
	}

	extra := []*Endpoint{
		NewEndpoint("/api/thing", "GET", echo("thing")),
		NewEndpoint("/api/thing", "POST", echo("thing")),
		NewEndpoint("/plain", "GET", echo("plain")),
	}
	if _, err := NewEndpoints(cfg, extra...); err == nil {
		t.Error("a binary answering a route the frontend has no +server.ts for was accepted")
	} else if !strings.Contains(err.Error(), "GET /plain") {
		t.Errorf("the error does not name the extra route: %v", err)
	}

}

func TestNegotiateFollowsKitsPreference(t *testing.T) {
	cases := []struct {
		accept string
		want   string
	}{
		{"*/*", "*"},
		{"text/html", "text/html"},
		{"text/html;q=0.1,*/*;q=0.9", "*"},
		{"text/*", "text/html"},
		{"application/json", ""},
		// A concrete subtype outranks a wildcard at the same q, which is why a
		// browser's Accept resolves to text/html.
		{"text/html,*/*", "text/html"},
		{"not a media type", ""},
	}
	for _, tc := range cases {
		if got := negotiate(tc.accept, "*", "text/html"); got != tc.want {
			t.Errorf("negotiate(%q) = %q, want %q", tc.accept, got, tc.want)
		}
	}
}

func TestRouteSlashPoliciesPrecedeEndpointAndPageDispatch(t *testing.T) {
	for _, policy := range []string{"never", "always", "ignore"} {
		cfg := endpointFixture(nil, []string{"GET"}, []string{"GET"})
		for i := range cfg.Routes {
			cfg.Routes[i].TrailingSlash = policy
		}
		h := newEndpoints(t, cfg, NewEndpoint("/api/thing", "GET", echo("endpoint-receipt")), NewEndpoint("/dual", "GET", echo("mixed-endpoint-receipt")))
		for _, test := range []struct{ path, accept, receipt string }{
			{"/api/thing", "text/plain", "endpoint-receipt"}, {"/plain", "text/html", "page"}, {"/dual", "text/plain", "mixed-endpoint-receipt"}, {"/dual", "text/html", "page"},
		} {
			for _, slash := range []string{"", "/"} {
				target := test.path + slash + "?q=a%2Bb"
				response := request(t, h, "GET", target, http.Header{"Accept": {test.accept}})
				wantLocation := ""
				if policy == "always" && slash == "" {
					wantLocation = "./" + strings.TrimPrefix(test.path[strings.LastIndex(test.path, "/"):], "/") + "/?q=a%2Bb"
				}
				if policy == "never" && slash == "/" {
					wantLocation = "../" + test.path[strings.LastIndex(test.path, "/")+1:] + "?q=a%2Bb"
				}
				if wantLocation != "" {
					if response.StatusCode != 308 || response.Header.Get("Location") != wantLocation || response.Header.Get("X-Sveltekit-Normalize") != "1" {
						t.Errorf("%s %s %s: status=%d headers=%v want location %s", policy, test.accept, target, response.StatusCode, response.Header, wantLocation)
					}
				} else if response.StatusCode != 200 || body(t, response) != test.receipt {
					t.Errorf("%s %s %s: status=%d", policy, test.accept, target, response.StatusCode)
				}
			}
		}
	}
}

func TestRouteSlashNormalizationPrecedesHandle(t *testing.T) {
	manifest := Manifest{Routes: []ManifestRoute{{ID: "/always", Pattern: `^/always/?$`, TrailingSlash: "always", Page: &ManifestPage{Leaf: 1}}}}
	calls := 0
	hook := Middleware(func(ctx context.Context, event *Event, resolve Resolve) (*http.Response, error) {
		calls++
		return resolve(ctx)
	})
	h := hook.Intercept(manifest.HandleConfig(), echo("canonical-page-receipt"))
	wrong := get(t, h, "/always?q=one")
	if wrong.Code != 308 || wrong.Header().Get("Location") != "./always/?q=one" || calls != 0 {
		t.Fatalf("redirect after hook: status=%d headers=%v calls=%d", wrong.Code, wrong.Header(), calls)
	}
	right := get(t, h, "/always/")
	if right.Code != 200 || right.Body.String() != "canonical-page-receipt" || calls != 1 {
		t.Fatalf("canonical request status=%d body=%s calls=%d", right.Code, right.Body.String(), calls)
	}
}

func TestRouteResolutionPrecedesSlashNormalizationAndHandle(t *testing.T) {
	manifest := Manifest{Routes: []ManifestRoute{
		{ID: "/always", Pattern: `^/always/?$`, TrailingSlash: "always", Page: &ManifestPage{Leaf: 1}},
		{ID: "/mixed", Pattern: `^/mixed/?$`, TrailingSlash: "always", Page: &ManifestPage{Leaf: 1}, Endpoint: &ManifestEndpoint{Methods: []string{"GET"}}},
	}}
	calls := 0
	hook := Middleware(func(ctx context.Context, event *Event, resolve Resolve) (*http.Response, error) {
		calls++
		return resolve(ctx)
	})
	app := hook.Intercept(manifest.HandleConfig(), newTestHandler(t))
	for _, path := range []string{"/always/__route.js", "/mixed/__route.js", "/always.html__route.js"} {
		rec := get(t, app, path)
		if rec.Code != 400 || strings.TrimSpace(rec.Body.String()) != "Server-side route resolution disabled" || rec.Header().Get("Location") != "" || calls != 0 {
			t.Fatalf("%s status=%d headers=%v body=%s hookCalls=%d", path, rec.Code, rec.Header(), rec.Body.String(), calls)
		}
	}
}

func TestEndpointStopsAtFirstKitSeparator(t *testing.T) {
	const id = "/[a]--[b]-[c]"
	cfg := endpointFixture(nil, nil, nil)
	cfg.Routes = []ManifestRoute{{ID: id, Pattern: `^\/([^/](?:(?!--)[^/])*?)--([^/](?:(?!-)[^/])*?)-([^/]+?)\/?$`, Params: []ManifestParam{{Name: "a"}, {Name: "b"}, {Name: "c"}}, Endpoint: &ManifestEndpoint{Methods: []string{"GET"}}}}
	h := newEndpoints(t, cfg, NewEndpoint(id, "GET", echo("matched")))
	for input, want := range map[string]string{"/a--b-c": "matched", "/a--bc": "page", "/a-b--c-d": "matched", "/a---b-c": "matched", "/a--b-": "page"} {
		if got := body(t, request(t, h, "GET", input, nil)); got != want {
			t.Errorf("%s: got %q, want %q", input, got, want)
		}
	}
}

func TestNegotiatedVaryThroughRequestMiddleware(t *testing.T) {
	const id = "/dual"
	m := Manifest{AppDir: "_app", Routes: []ManifestRoute{{ID: id, Pattern: "^/dual/?$", Page: &ManifestPage{Leaf: 0}, Endpoint: &ManifestEndpoint{Methods: []string{"GET"}}}}}
	ls, err := NewLoads(m.LoadConfig("https://example.test"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		accept, vary, tag, want string
		code                    int
	}{
		{"text/html", "Origin", "", "Origin, Accept", 503},
		{"application/json", "Cookie", "", "Cookie, Accept", 503},
		{"application/json", "Origin", `"v1"`, "Origin, Accept", 304},
		{"text/html", "*", `"v1"`, "*", 304},
		{"application/json", "Origin, ACCEPT", `"v1"`, "Origin, ACCEPT", 304},
	} {
		reply := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("ETag", `"v1"`)
			if tc.tag == "" {
				http.Error(w, "unavailable", 503)
				return
			}
			io.WriteString(w, "ok")
		})
		es, err := NewEndpoints(m.EndpointConfig("https://example.test"), NewEndpoint(id, "GET", reply))
		if err != nil {
			t.Fatal(err)
		}
		cfg := m.HandleConfig()
		cfg.Loads = ls
		h := Middleware(func(ctx context.Context, e *Event, resolve Resolve) (*http.Response, error) {
			if err := e.SetHeader("Vary", tc.vary); err != nil {
				return nil, err
			}
			return resolve(ctx)
		}).Intercept(cfg, ls.Intercept(es.Intercept(reply)))
		rec := mwDo(h, "GET", id, http.Header{"Accept": {tc.accept}, "If-None-Match": {tc.tag}})
		if got := strings.Join(rec.Header().Values("Vary"), ", "); got != tc.want || rec.Code != tc.code {
			t.Errorf("%+v: got status %d Vary %q body %s", tc, rec.Code, got, rec.Body.String())
		}
	}
}

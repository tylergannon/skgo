package skgo

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/tylergannon/skgo/internal/kithash"
)

const testIndexHTML = "<!doctype html><html><body>boot</body></html>"

const testManifest = `{
	"appDir": "_app",
	"base": "",
	"version": "1788665374100",
	"routes": [
		{ "id": "/", "pattern": "^\\/$" },
		{ "id": "/about", "pattern": "^\\/about\\/?$" },
		{ "id": "/items/[id]", "pattern": "^\\/items\\/([^/]+?)\\/?$" },
		{ "id": "/docs/[...rest]", "pattern": "^\\/docs(?:\\/([^]*))?\\/?$" }
	]
}`

func testBuildFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":         {Data: []byte(testIndexHTML)},
		"skgo.manifest.json": {Data: []byte(testManifest)},
		"client/_app/version.json": {
			Data: []byte(`{"version":"1788665374100"}`),
		},
		"client/_app/immutable/entry/start.DWsVriQH.js": {
			Data: []byte("export const start = 1;\n"),
		},
		"client/favicon.svg": {Data: []byte("<svg/>")},
	}
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := NewStaticHandler(testBuildFS())
	if err != nil {
		t.Fatalf("NewStaticHandler: %v", err)
	}
	return h
}

func do(t *testing.T, h http.Handler, method, target string, header http.Header) *http.Response {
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

func body(t *testing.T, resp *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	resp.Body.Close()
	return string(b)
}

func TestStaticHandlerServesExactClientFile(t *testing.T) {
	h := newTestHandler(t)

	resp := do(t, h, http.MethodGet, "/_app/version.json", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := body(t, resp); got != `{"version":"1788665374100"}` {
		t.Errorf("body = %q", got)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if resp.Header.Get("ETag") == "" {
		t.Error("missing ETag")
	}
}

func TestClientRemoteAssetShadowsRecordedPrerenderForHTTP(t *testing.T) {
	const id = "abc123/buildReceipt"
	const payload = "atlas"
	rel := "_app/remote/" + id + "/" + payload
	client := artifactBytes(t, "result", "client:atlas")
	build := fstest.MapFS{
		"index.html":             {Data: []byte(testIndexHTML)},
		"skgo.manifest.json":     {Data: []byte(`{"appDir":"_app","routes":[],"prerendered":["/` + rel + `"]}`)},
		"client/" + rel:          {Data: client},
		"client/.keep":           {Data: []byte("client")},
		"prerendered/" + rel:     {Data: artifactBytes(t, "result", "build:atlas")},
		"prerendered/index.html": {Data: []byte("page")},
	}
	h, err := NewStaticHandler(build)
	if err != nil {
		t.Fatal(err)
	}
	resp := do(t, h, http.MethodGet, "/"+rel, nil)
	if resp.StatusCode != http.StatusOK || body(t, resp) != string(client) {
		t.Fatalf("HTTP did not serve the higher-priority client bytes: status=%d body=%q", resp.StatusCode, resp.Body)
	}
}

func TestStaticHandlerRejectsMalformedRecordedRemoteArtifactAtStartup(t *testing.T) {
	const rel = "_app/remote/abc123/buildReceipt/payload"
	build := fstest.MapFS{
		"index.html":             {Data: []byte(testIndexHTML)},
		"skgo.manifest.json":     {Data: []byte(`{"appDir":"_app","routes":[],"prerendered":["/` + rel + `"]}`)},
		"client/.keep":           {Data: []byte("client")},
		"prerendered/" + rel:     {Data: []byte(`{"type":"result","data":"["}`)},
		"prerendered/index.html": {Data: []byte("page")},
	}
	if _, err := NewStaticHandler(build); err == nil || !strings.Contains(err.Error(), rel) {
		t.Fatalf("malformed recorded remote startup error = %v", err)
	}
}

func TestStaticHandlerImmutableCacheHeader(t *testing.T) {
	h := newTestHandler(t)

	resp := do(t, h, http.MethodGet, "/_app/immutable/entry/start.DWsVriQH.js", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q", cc)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
		t.Errorf("Content-Type = %q, want text/javascript", ct)
	}
}

func TestStaticHandlerNonImmutableFileHasNoImmutableCache(t *testing.T) {
	h := newTestHandler(t)

	resp := do(t, h, http.MethodGet, "/favicon.svg", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if cc := resp.Header.Get("Cache-Control"); strings.Contains(cc, "immutable") {
		t.Errorf("Cache-Control = %q, should not be immutable", cc)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "image/svg+xml") {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestStaticHandlerAppDirMissIs404WithEmptyBody(t *testing.T) {
	h := newTestHandler(t)

	resp := do(t, h, http.MethodGet, "/_app/immutable/chunks/nope.js", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	if got := body(t, resp); got != "" {
		t.Errorf("body = %q, want empty (never the boot document)", got)
	}
}

func TestStaticHandlerKnownRoutesServeBootDocument(t *testing.T) {
	h := newTestHandler(t)

	for _, path := range []string{"/", "/about", "/about/", "/items/42", "/items/7"} {
		resp := do(t, h, http.MethodGet, path, nil)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", path, resp.StatusCode)
			continue
		}
		if ct := resp.Header.Get("Content-Type"); ct != "text/html; charset=utf-8" {
			t.Errorf("%s: Content-Type = %q", path, ct)
		}
		if got := body(t, resp); got != testIndexHTML {
			t.Errorf("%s: body = %q, want boot document", path, got)
		}
	}
}

func TestStaticHandlerUnknownPathServesBootDocumentWith404(t *testing.T) {
	h := newTestHandler(t)

	resp := do(t, h, http.MethodGet, "/nope", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if got := body(t, resp); got != testIndexHTML {
		t.Errorf("body = %q, want boot document", got)
	}
}

func TestStaticHandlerETagAnswers304(t *testing.T) {
	h := newTestHandler(t)

	resp := do(t, h, http.MethodGet, "/_app/version.json", nil)
	etag := resp.Header.Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag")
	}
	body(t, resp)

	resp2 := do(t, h, http.MethodGet, "/_app/version.json", http.Header{"If-None-Match": {etag}})
	if resp2.StatusCode != http.StatusNotModified {
		t.Fatalf("status = %d, want 304", resp2.StatusCode)
	}
	if got := body(t, resp2); got != "" {
		t.Errorf("304 body = %q, want empty", got)
	}
}

func TestStaticHandlerHEAD(t *testing.T) {
	h := newTestHandler(t)

	resp := do(t, h, http.MethodHead, "/", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := body(t, resp); got != "" {
		t.Errorf("HEAD body = %q, want empty", got)
	}

	resp2 := do(t, h, http.MethodHead, "/_app/version.json", nil)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp2.StatusCode)
	}
	if got := body(t, resp2); got != "" {
		t.Errorf("HEAD body = %q, want empty", got)
	}
}

func TestStaticHandlerRejectsOtherMethods(t *testing.T) {
	h := newTestHandler(t)

	resp := do(t, h, http.MethodPost, "/", nil)
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", resp.StatusCode)
	}
	if allow := resp.Header.Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("Allow = %q", allow)
	}
}

func TestStaticHandlerRejectsTraversal(t *testing.T) {
	h := newTestHandler(t)

	// httptest.NewRequest parses the target; use the raw form the net/http
	// server would hand us for an unnormalized path.
	req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	req.URL.Path = "/../secret"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	resp := rec.Result()
	if resp.StatusCode == http.StatusOK {
		t.Fatalf("traversal returned 200")
	}
	if got := body(t, resp); strings.Contains(got, "secret") {
		t.Errorf("body leaked: %q", got)
	}
}

func TestNewStaticHandlerRequiresIndexAndManifest(t *testing.T) {
	t.Run("no index.html", func(t *testing.T) {
		build := testBuildFS()
		delete(build, "index.html")
		if _, err := NewStaticHandler(build); err == nil {
			t.Fatal("want error when index.html is missing")
		}
	})

	t.Run("no manifest", func(t *testing.T) {
		build := testBuildFS()
		delete(build, "skgo.manifest.json")
		if _, err := NewStaticHandler(build); err == nil {
			t.Fatal("want error when skgo.manifest.json is missing")
		}
	})

	t.Run("bad manifest json", func(t *testing.T) {
		build := testBuildFS()
		build["skgo.manifest.json"] = &fstest.MapFile{Data: []byte("{")}
		if _, err := NewStaticHandler(build); err == nil {
			t.Fatal("want error for malformed manifest")
		}
	})

	t.Run("bad route pattern", func(t *testing.T) {
		build := testBuildFS()
		build["skgo.manifest.json"] = &fstest.MapFile{
			Data: []byte(`{"appDir":"_app","routes":[{"id":"/","pattern":"("}]}`),
		}
		if _, err := NewStaticHandler(build); err == nil {
			t.Fatal("want error for uncompilable route pattern")
		}
	})
}

func TestStaticHandlerSubFSFromEmbedRoot(t *testing.T) {
	// The example embeds the parent of build/, so callers pass fs.Sub(...).
	outer := fstest.MapFS{}
	for name, file := range testBuildFS() {
		outer["build/"+name] = file
	}
	sub, err := fs.Sub(outer, "build")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	h, err := NewStaticHandler(sub)
	if err != nil {
		t.Fatalf("NewStaticHandler: %v", err)
	}
	resp := do(t, h, http.MethodGet, "/items/1", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
}

// TestStaticHandlerServesARestParameterRoute: kit writes its route patterns as
// JavaScript regular expressions, and a `[...rest]` segment comes out as
// `(?:/([^]*))?`. Go's regexp cannot compile `[^]` at all, so before this was
// translated an app with one rest route could not start.
func TestStaticHandlerServesARestParameterRoute(t *testing.T) {
	h := newTestHandler(t)
	for _, path := range []string{"/docs", "/docs/guide", "/docs/guide/getting-started"} {
		resp := do(t, h, http.MethodGet, path, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200 with the boot document", path, resp.StatusCode)
		}
		if got := body(t, resp); got != testIndexHTML {
			t.Fatalf("GET %s did not serve the boot document", path)
		}
	}
}

// Rest captures include newlines. Escaped literals must remain unchanged.
func TestKitPatternLeavesEverythingElseAlone(t *testing.T) {
	for src, want := range map[string]string{
		`^\/$`:                     `^\/$`,
		`^\/items\/([^/]+?)\/?$`:   `^\/items\/([^/]+?)\/?$`,
		`^\/docs(?:\/([^]*))?\/?$`: `^\/docs(?:\/([\s\S]*))?\/?$`,
		`^\/x\/y([^]*?)z\/?$`:      `^\/x\/y([\s\S]*?)z\/?$`,
		// A literal `[`, `^` or `]` in a route segment arrives escaped, and an
		// escaped bracket must not be mistaken for the rest construct.
		`^\/a\[\^\]b\/?$`: `^\/a\[\^\]b\/?$`,
	} {
		route, err := compileKitRoute(src)
		if err != nil {
			t.Fatal(err)
		}
		if got := route.pattern.String(); got != want {
			t.Fatalf("kitPattern(%q) = %q, want %q", src, got, want)
		}
	}
}

// TestTheDocumentAnswersItsOwnETag closes the loop the handler left open: it
// advertised a validator on every boot document and then ignored the one the
// browser offered back, so a reload transferred the whole document again. The
// ETag is only a promise if a conditional request can collect on it.
func TestTheDocumentAnswersItsOwnETag(t *testing.T) {
	h := newTestHandler(t)

	first := do(t, h, http.MethodGet, "/about", nil)
	etag := first.Header.Get("ETag")
	if etag == "" {
		t.Fatal("the boot document carries no ETag")
	}
	if got := body(t, first); got != testIndexHTML {
		t.Fatalf("the first response was not the boot document: %q", got)
	}

	second := do(t, h, http.MethodGet, "/about", http.Header{"If-None-Match": {etag}})
	if second.StatusCode != http.StatusNotModified {
		t.Errorf("a request offering the document's own ETag got %d, want 304", second.StatusCode)
	}
	if got := body(t, second); got != "" {
		t.Errorf("a 304 carried a body of %d bytes", len(got))
	}
	// RFC 9110: a 304 repeats the validator and must not claim a length it is
	// not sending.
	if got := second.Header.Get("ETag"); got != etag {
		t.Errorf("the 304 returned ETag %q, want %q", got, etag)
	}
	if got := second.Header.Get("Content-Length"); got != "" {
		t.Errorf("the 304 declared Content-Length %q", got)
	}
}

func TestFiniteDocumentETagFollowsKit34Rules(t *testing.T) {
	document := "<html><body>literal document</body></html>"
	for _, tc := range []struct {
		name    string
		shared  *loadRequest
		headers documentHeaders
		want    string
	}{
		{"ordinary bytes", nil, documentHeaders{}, `"` + kithash.Bytes([]byte(document)) + `"`},
		{"application etag", &loadRequest{jar: &cookieJar{}, responseState: &responseState{headers: http.Header{"Etag": {`"application"`}}}}, documentHeaders{}, `"application"`},
		{"no store", &loadRequest{jar: &cookieJar{}, responseState: &responseState{headers: http.Header{"Cache-Control": {"private, no-store"}}}}, documentHeaders{}, ""},
		{"nonce in document", nil, documentHeaders{Nonce: "one-time", ScriptNeedsNonce: true}, ""},
		{"template nonce without script policy", nil, documentHeaders{Nonce: "one-time"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			body := document
			if tc.headers.Nonce != "" {
				body = `<script nonce="one-time"></script>`
			}
			(&SSR{}).write(rec, httptest.NewRequest(http.MethodGet, "/", nil), tc.shared, body, http.StatusOK, tc.headers)
			if got := rec.Header().Get("ETag"); got != tc.want {
				t.Errorf("ETag = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFiniteDocumentRevalidatesApplicationETag(t *testing.T) {
	shared := &loadRequest{jar: &cookieJar{}, responseState: &responseState{headers: http.Header{"Etag": {`"app-v1"`}}}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("If-None-Match", `"app-v1"`)
	(&SSR{}).write(rec, req, shared, "<html>document</html>", http.StatusOK, documentHeaders{})
	if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Fatalf("status %d, body %q; want 304 and no body", rec.Code, rec.Body.String())
	}
}

// A validator matches when it is one of the offered ones, or when the client
// offers `*`; a weak validator matches its own strong form, because the
// comparison a conditional GET uses is the weak one.
func TestTheDocumentETagIsComparedTheWayHTTPSaysToCompareIt(t *testing.T) {
	h := newTestHandler(t)
	etag := do(t, h, http.MethodGet, "/", nil).Header.Get("ETag")

	for _, tc := range []struct {
		name  string
		offer string
		want  int
	}{
		{"the exact validator", etag, http.StatusNotModified},
		{"a list containing it", `"someone-elses", ` + etag, http.StatusNotModified},
		{"the weak form of it", "W/" + etag, http.StatusNotModified},
		{"any validator at all", "*", http.StatusNotModified},
		{"a stale validator", `"0000000000000000"`, http.StatusOK},
		{"nothing offered", "", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := http.Header{}
			if tc.offer != "" {
				header.Set("If-None-Match", tc.offer)
			}
			resp := do(t, h, http.MethodGet, "/", header)
			if resp.StatusCode != tc.want {
				t.Errorf("If-None-Match %q got %d, want %d", tc.offer, resp.StatusCode, tc.want)
			}
		})
	}
}

// A 404 boot document is still the same bytes, so it still validates — but it
// has to stay a 404. Answering 304 to a request the server would have refused
// tells the client the *error* page it already has is still current, which is
// true, and kit's router renders +error.svelte from it either way.
func TestAConditionalRequestForAMissingPageStays404(t *testing.T) {
	h := newTestHandler(t)

	first := do(t, h, http.MethodGet, "/no-such-page", nil)
	if first.StatusCode != http.StatusNotFound {
		t.Fatalf("GET /no-such-page: status %d, want 404", first.StatusCode)
	}

	second := do(t, h, http.MethodGet, "/no-such-page", http.Header{"If-None-Match": {first.Header.Get("ETag")}})
	if second.StatusCode != http.StatusNotFound {
		t.Errorf("a conditional request for a missing page got %d, want 404", second.StatusCode)
	}
	if got := body(t, second); got != testIndexHTML {
		t.Errorf("the 404 stopped returning the document kit's client needs to render +error.svelte")
	}
}

// HEAD gets the same answer as GET, minus the body — including the 304.
func TestAConditionalHEADIsAnsweredLikeAConditionalGET(t *testing.T) {
	h := newTestHandler(t)
	etag := do(t, h, http.MethodGet, "/", nil).Header.Get("ETag")

	resp := do(t, h, http.MethodHead, "/", http.Header{"If-None-Match": {etag}})
	if resp.StatusCode != http.StatusNotModified {
		t.Errorf("conditional HEAD got %d, want 304", resp.StatusCode)
	}
}

// Kit recognises a data request by its pathname suffix before it routes
// anything (`has_data_suffix` in `src/pathname.js`, called at the top of
// `runtime/server/respond.js`), and then branches on `is_data_request` at
// every rendering decision. skgo did neither: it matched the data URL against
// the page routes, and because kit's route patterns end `\/?$` a one-segment
// data URL matches its own page. `/todos/__data.json` came back 200 text/html,
// and kit's client `JSON.parse`d the boot document.
//
// A 200 is the worst of the possible answers, because the failure lands inside
// kit's client instead of at this boundary.

func TestADataRequestIsNeverAnsweredWithTheDocument(t *testing.T) {
	h := newTestHandler(t)

	for _, path := range []string{
		"/about/__data.json",        // one segment: matched its own page route
		"/__data.json",              // the root route
		"/items/7/__data.json",      // a bracketed route
		"/docs/a/b/__data.json",     // swallowed by [...rest]
		"/about.html__data.json",    // kit's HTML_DATA_SUFFIX form
		"/no-such-page/__data.json", // no route at all
	} {
		t.Run(path, func(t *testing.T) {
			resp := do(t, h, http.MethodGet, path, nil)
			if ct := resp.Header.Get("Content-Type"); strings.HasPrefix(ct, "text/html") {
				t.Errorf("answered with Content-Type %q", ct)
			}
			if got := body(t, resp); strings.Contains(got, "<html") || got == testIndexHTML {
				t.Errorf("answered with the boot document: %q", got)
			}
			if resp.StatusCode == http.StatusOK {
				t.Errorf("answered 200; kit never answers a data request 200 with a page")
			}
		})
	}
}

// The status is the thing kit's client keys on. `load_data` refuses to parse
// anything but a 2xx, and its hydration path singles 404 out — "if
// __data.json returned 404, the route doesn't exist — don't reload or we
// loop" — so a 404 leaves the client rendering the route itself rather than
// reloading. Any other status sends it into a full page reload.
func TestADataRequestIsRefusedWithA404TheClientUnderstands(t *testing.T) {
	h := newTestHandler(t)

	resp := do(t, h, http.MethodGet, "/about/__data.json", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	// kit's client spreads the JSON body over `{status}` when the content type
	// says JSON, so the body has to be an App.Error and nothing else.
	var appError struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
	}
	raw := body(t, resp)
	if err := json.Unmarshal([]byte(raw), &appError); err != nil {
		t.Fatalf("the body is not JSON, so kit's client cannot read it: %v\n%s", err, raw)
	}
	if appError.Status != 404 || appError.Message == "" {
		t.Errorf("body = %s, want an App.Error naming the 404", raw)
	}
	if cc := resp.Header.Get("Cache-Control"); !strings.Contains(cc, "no-store") {
		t.Errorf("Cache-Control = %q; a data response must not be cached", cc)
	}
}

// Kit's other pathname suffix, for `preloadCode` route resolution
// (`has_resolution_suffix`, `src/pathname.js`). It is a JavaScript module the
// client imports; the boot document served in its place is a syntax error
// inside a dynamic import, which is even harder to read than a bad JSON.parse.
func TestARouteResolutionRequestIsNeverAnsweredWithTheDocument(t *testing.T) {
	h := newTestHandler(t)

	// Kit's answer when `router.resolution` is `client`, its default and the
	// only mode skgo serves. Taken from
	// `runtime/server/page/server_routing.js` and confirmed on the wire
	// against this app's own `vp dev` server, so both modes agree.
	for _, path := range []string{"/about/__route.js", "/__route.js", "/about.html__route.js"} {
		resp := do(t, h, http.MethodGet, path, nil)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", path, resp.StatusCode)
		}
		got := strings.TrimSpace(body(t, resp))
		if got != "Server-side route resolution disabled" {
			t.Errorf("%s: body %q, want kit's own refusal", path, got)
		}
	}
}

// A page whose own name ends in the suffix is not a data request — the suffix
// is a whole final segment, or an `.html` variant of one. `/my__data.json` is
// an ordinary path and `/items/[id]` matches it.
func TestOnlyKitsOwnSuffixCountsAsADataRequest(t *testing.T) {
	h := newTestHandler(t)

	resp := do(t, h, http.MethodGet, "/items/my__data.json", nil)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("/items/my__data.json: status %d, want 200 — it is a page, not a data request", resp.StatusCode)
	}
	if got := body(t, resp); got != testIndexHTML {
		t.Errorf("/items/my__data.json did not get the boot document")
	}
}

// prerenderedBuildFS is a build with one prerendered page, one prerendered
// non-HTML asset, and the `.br`/`.gz` siblings kit's `builder.compress` writes.
//
// `/about` is deliberately absent from `routes`: kit removes a prerendered route
// from the table it generates the manifest from, so the file is the only thing
// that can answer it.
func prerenderedBuildFS() fstest.MapFS {
	build := testBuildFS()
	build["skgo.manifest.json"] = &fstest.MapFile{Data: []byte(`{
		"appDir": "_app",
		"base": "",
		"version": "1788665374100",
		"routes": [
			{ "id": "/", "pattern": "^\\/$" },
			{ "id": "/items/[id]", "pattern": "^\\/items\\/([^/]+?)\\/?$" }
		],
		"prerendered": ["/about", "/about/__data.json", "/guide/", "/feed.xml", "/old"],
		"precompressed": true
	}`)}
	build["prerendered/about.html"] = &fstest.MapFile{Data: []byte("<!doctype html><p>about</p>")}
	build["prerendered/about/__data.json"] = &fstest.MapFile{Data: []byte(`{"type":"data","nodes":[]}`)}
	build["prerendered/about.html.gz"] = &fstest.MapFile{Data: []byte("gzipped about")}
	build["prerendered/about.html.br"] = &fstest.MapFile{Data: []byte("brotlied about")}
	build["prerendered/guide/index.html"] = &fstest.MapFile{Data: []byte("<!doctype html><p>guide</p>")}
	build["prerendered/feed.xml"] = &fstest.MapFile{Data: []byte("<rss/>")}
	build["prerendered/old.html"] = &fstest.MapFile{Data: []byte(`<script>location.href="/target?from=atlas";</script><meta http-equiv="refresh" content="0;url=/target?from=atlas">`)}
	build["prerendered/stray.html"] = &fstest.MapFile{Data: []byte("not recorded")}
	build["client/_app/immutable/entry/start.DWsVriQH.js.br"] = &fstest.MapFile{Data: []byte("brotlied start")}
	return build
}

func newPrerenderedHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := NewStaticHandler(prerenderedBuildFS())
	if err != nil {
		t.Fatalf("NewStaticHandler: %v", err)
	}
	return h
}

// A prerendered page is a file the build wrote, and it is the only thing that
// serves that path: kit drops the route, so falling through would 404.
func TestAPrerenderedPageIsServedFromItsFile(t *testing.T) {
	h := newPrerenderedHandler(t)

	cases := map[string]string{
		"/about":             "<!doctype html><p>about</p>",
		"/about/__data.json": `{"type":"data","nodes":[]}`,
		"/guide/":            "<!doctype html><p>guide</p>",
		"/feed.xml":          "<rss/>",
	}
	for path, want := range cases {
		resp := do(t, h, http.MethodGet, path, nil)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d, want 200", path, resp.StatusCode)
			continue
		}
		if got := body(t, resp); got != want {
			t.Errorf("%s: body %q, want %q", path, got, want)
		}
	}

	if ct := do(t, h, http.MethodGet, "/feed.xml", nil).Header.Get("Content-Type"); !strings.Contains(ct, "xml") {
		t.Errorf("/feed.xml: Content-Type %q, want an XML type", ct)
	}
}

func TestAPrerenderedRedirectUsesKitsCanonicalHTMLArtifact(t *testing.T) {
	h := newPrerenderedHandler(t)
	want := `<script>location.href="/target?from=atlas";</script><meta http-equiv="refresh" content="0;url=/target?from=atlas">`

	resp := do(t, h, http.MethodGet, "/old", nil)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Location") != "" {
		t.Fatalf("canonical redirect artifact: status %d, Location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("canonical redirect artifact Content-Type %q, want text/html", got)
	}
	if got := body(t, resp); got != want {
		t.Fatalf("canonical redirect artifact body %q, want %q", got, want)
	}

	resp = do(t, h, http.MethodHead, "/old", nil)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Location") != "" || body(t, resp) != "" {
		t.Fatalf("HEAD redirect artifact: status %d, Location %q, body %q", resp.StatusCode, resp.Header.Get("Location"), body(t, resp))
	}

	resp = do(t, h, http.MethodGet, "/old/?q=1", nil)
	if resp.StatusCode != http.StatusPermanentRedirect || resp.Header.Get("Location") != "../old?q=1" {
		t.Fatalf("slash alias: status %d, Location %q, want 308 ../old?q=1", resp.StatusCode, resp.Header.Get("Location"))
	}
}

func TestPrerenderedRedirectRejectsMutatingAndUnknownMethods(t *testing.T) {
	h := newPrerenderedHandler(t)
	for _, method := range []string{http.MethodPost, http.MethodOptions} {
		for _, target := range []string{"/old", "/old/"} {
			resp := do(t, h, method, target, nil)
			if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != "GET, HEAD" {
				t.Errorf("%s %s: status %d Allow %q, want 405 and GET, HEAD", method, target, resp.StatusCode, resp.Header.Get("Allow"))
			}
		}
	}
}

// The static file server ignores a trailing slash, so `/about/` would be served
// from `about.html` and quietly defeat the app's trailing-slash choice. Kit
// redirects instead, off the same set and with a relative location.
func TestTheOtherTrailingSlashFormOfAPrerenderedPageRedirects(t *testing.T) {
	h := newPrerenderedHandler(t)

	resp := do(t, h, http.MethodGet, "/about/", nil)
	if resp.StatusCode != http.StatusPermanentRedirect {
		t.Fatalf("/about/: status %d, want 308", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != "../about" {
		t.Errorf("/about/: Location %q, want ../about", got)
	}

	resp = do(t, h, http.MethodGet, "/guide?q=1", nil)
	if resp.StatusCode != http.StatusPermanentRedirect {
		t.Fatalf("/guide: status %d, want 308", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != "./guide/?q=1" {
		t.Errorf("/guide: Location %q, want ./guide/?q=1", got)
	}
}

// Kit 3 prefixes a relative segment with ./ so a colon stays in the path.
func TestAPrerenderedColonPathRedirectStaysOnTheSameOrigin(t *testing.T) {
	build := testBuildFS()
	build["skgo.manifest.json"] = &fstest.MapFile{Data: []byte(`{"appDir":"_app","routes":[],"prerendered":["/foo:bar/"]}`)}
	build["prerendered/foo:bar/index.html"] = &fstest.MapFile{Data: []byte("<!doctype html><p>colon page</p>")}
	h, err := NewStaticHandler(build)
	if err != nil {
		t.Fatal(err)
	}
	resp := do(t, h, http.MethodGet, "/foo:bar?q=1", nil)
	if resp.StatusCode != http.StatusPermanentRedirect {
		t.Fatalf("status %d, want 308", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != "./foo:bar/?q=1" {
		t.Fatalf("Location %q, want ./foo:bar/?q=1", got)
	}
	resp = do(t, h, http.MethodGet, "/foo:bar/?q=1", nil)
	if resp.StatusCode != http.StatusOK || body(t, resp) != "<!doctype html><p>colon page</p>" {
		t.Fatal("redirect target did not serve the fixture page")
	}
}

// A manifest that names a prerendered path the build has no file for is a build
// that lost something between writing the tree and writing the manifest. It
// would surface as a 404 on a page that exists.
func TestAPrerenderedPathWithNoFileRefusesToStart(t *testing.T) {
	build := prerenderedBuildFS()
	delete(build, "prerendered/about.html")

	if _, err := NewStaticHandler(build); err == nil {
		t.Fatal("a build whose prerendered page is missing was accepted")
	} else if !strings.Contains(err.Error(), "/about") {
		t.Errorf("the error does not name the missing page: %v", err)
	}
}

func TestUnlistedPrerenderedFileDoesNotBecomeAStaticRoute(t *testing.T) {
	h := newPrerenderedHandler(t)
	resp := do(t, h, http.MethodGet, "/stray", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unlisted file answered with status %d, want 404", resp.StatusCode)
	}
	resp = do(t, h, http.MethodGet, "/about", nil)
	if resp.StatusCode != http.StatusOK || body(t, resp) != "<!doctype html><p>about</p>" {
		t.Fatalf("listed file did not remain servable: status %d, body %q", resp.StatusCode, body(t, resp))
	}
}

func TestBasePrerenderedRedirectKeepsItsNativePathBoundary(t *testing.T) {
	build := testBuildFS()
	build["skgo.manifest.json"] = &fstest.MapFile{Data: []byte(`{"appDir":"_app","base":"/base","routes":[],"prerendered":["/base/old"]}`)}
	build["prerendered/old.html"] = &fstest.MapFile{Data: []byte(`<script>location.href="/base/target?from=atlas";</script><meta http-equiv="refresh" content="0;url=/base/target?from=atlas">`)}
	h, err := NewStaticHandler(build)
	if err != nil {
		t.Fatal(err)
	}
	resp := do(t, h, http.MethodGet, "/base/old", nil)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Location") != "" {
		t.Fatalf("base canonical artifact: status %d, Location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	resp = do(t, h, http.MethodGet, "/base/old/?q=1", nil)
	if resp.StatusCode != http.StatusPermanentRedirect || resp.Header.Get("Location") != "../old?q=1" {
		t.Fatalf("base slash alias: status %d, Location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	resp = do(t, h, http.MethodGet, "/old", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("path outside base answered with status %d, want 404", resp.StatusCode)
	}
}

func mappedPrerenderedBuildFS() fstest.MapFS {
	build := testBuildFS()
	logical := []string{
		"target.html",
		"target?from=atlas.html",
		"target?from=beacon.html",
		"synthetic.html",
		"synthetic.html.br",
		"synthetic.html.gz",
		"stray.html",
	}
	mapping := make(map[string]string, len(logical))
	for _, name := range logical {
		physical := mappedPhysicalName(name)
		mapping[name] = physical
	}
	manifest := map[string]any{
		"appDir":           "_app",
		"routes":           []any{},
		"prerendered":      []string{"/target", "/target?from=atlas", "/target?from=beacon", "/target%3Ffrom=atlas", "/synthetic"},
		"prerenderedFiles": mapping,
	}
	raw, _ := json.Marshal(manifest)
	build["skgo.manifest.json"] = &fstest.MapFile{Data: raw}
	build[mapping["target.html"]] = &fstest.MapFile{Data: []byte("canonical pathname bytes")}
	build[mapping["target?from=atlas.html"]] = &fstest.MapFile{Data: []byte("atlas query artifact bytes")}
	build[mapping["target?from=beacon.html"]] = &fstest.MapFile{Data: []byte("beacon query artifact bytes")}
	build["prerendered/target%3Ffrom=atlas.html"] = &fstest.MapFile{Data: []byte("encoded question artifact bytes")}
	build[mapping["synthetic.html"]] = &fstest.MapFile{Data: []byte("synthetic identity")}
	build[mapping["synthetic.html.br"]] = &fstest.MapFile{Data: []byte("synthetic brotli")}
	build[mapping["synthetic.html.gz"]] = &fstest.MapFile{Data: []byte("synthetic gzip")}
	build[mapping["stray.html"]] = &fstest.MapFile{Data: []byte("unlisted mapped file")}
	return build
}

func mappedPhysicalName(logical string) string {
	sum := sha256.Sum256([]byte(logical))
	return "prerendered-files/" + hex.EncodeToString(sum[:])
}

func TestMappedQueryPrerenderedFilesPreservePathnameSelectionAndCompression(t *testing.T) {
	build := mappedPrerenderedBuildFS()
	h, err := NewStaticHandler(build)
	if err != nil {
		t.Fatalf("NewStaticHandler: %v", err)
	}

	// The request query is deliberately present, but Kit's static middleware
	// looks up by URL pathname. Distinct bytes make accidental query routing
	// observable.
	resp := do(t, h, http.MethodGet, "/target?from=atlas", nil)
	if resp.StatusCode != http.StatusOK || body(t, resp) != "canonical pathname bytes" {
		t.Fatalf("query request selected a noncanonical artifact: status %d body %q", resp.StatusCode, body(t, resp))
	}
	if got := do(t, h, http.MethodGet, "/target", nil).Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("canonical Content-Type %q", got)
	}

	for logical, want := range map[string]string{
		"target?from=atlas.html":  "atlas query artifact bytes",
		"target?from=beacon.html": "beacon query artifact bytes",
	} {
		meta, ok := h.(*staticHandler).prerenderedFiles[logical]
		if !ok || len(meta.variants) != 1 {
			t.Fatalf("query artifact %q was not indexed: %#v", logical, meta)
		}
		got, err := fs.ReadFile(build, meta.variants[0].name)
		if err != nil || string(got) != want {
			t.Fatalf("query artifact %q physical content = %q, err %v", logical, got, err)
		}
		if meta.contentType != "text/html; charset=utf-8" {
			t.Errorf("query artifact %q Content-Type = %q", logical, meta.contentType)
		}
	}
	encodedMeta, ok := h.(*staticHandler).prerenderedFiles["target%3Ffrom=atlas.html"]
	if !ok || encodedMeta.variants[0].name != "prerendered/target%3Ffrom=atlas.html" {
		t.Fatalf("literal encoded question filename was not kept in the ordinary tree: %#v", encodedMeta)
	}
	encodedBytes, err := fs.ReadFile(build, encodedMeta.variants[0].name)
	if err != nil || string(encodedBytes) != "encoded question artifact bytes" {
		t.Fatalf("literal encoded question artifact = %q, err %v", encodedBytes, err)
	}

	for _, tc := range []struct {
		accept, encoding, want string
	}{
		{"", "", "synthetic identity"},
		{"br", "br", "synthetic brotli"},
		{"gzip", "gzip", "synthetic gzip"},
	} {
		resp = do(t, h, http.MethodGet, "/synthetic", http.Header{"Accept-Encoding": {tc.accept}})
		if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Encoding") != tc.encoding || body(t, resp) != tc.want {
			t.Fatalf("mapped %q response: status %d encoding %q body %q", tc.accept, resp.StatusCode, resp.Header.Get("Content-Encoding"), body(t, resp))
		}
		if got := resp.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Fatalf("mapped %q Content-Type %q", tc.accept, got)
		}
	}
	for _, target := range []string{"/stray", "/" + mappedPhysicalName("target?from=atlas.html")} {
		resp := do(t, h, http.MethodGet, target, nil)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("unlisted mapped storage %q answered with status %d, want 404", target, resp.StatusCode)
		}
	}
}

func TestMappedOnlyPrerenderedTreeAndLegacyBuild(t *testing.T) {
	queryOnly := testBuildFS()
	physical := mappedPhysicalName("only?query.html")
	queryOnly["skgo.manifest.json"] = &fstest.MapFile{Data: []byte(`{"appDir":"_app","prerendered":["/only?query"],"prerenderedFiles":{"only?query.html":"` + physical + `"}}`)}
	queryOnly[physical] = &fstest.MapFile{Data: []byte("only query artifact")}
	if _, err := NewStaticHandler(queryOnly); err != nil {
		t.Fatalf("all-query mapped-only build: %v", err)
	}

	legacy := prerenderedBuildFS()
	if _, err := NewStaticHandler(legacy); err != nil {
		t.Fatalf("legacy build without mapping: %v", err)
	}
}

func TestQueryOnlyPrerenderedInventoryDoesNotClaimHTTPPathnames(t *testing.T) {
	build := testBuildFS()
	logical := "only?query.html"
	physical := mappedPhysicalName(logical)
	build["skgo.manifest.json"] = &fstest.MapFile{Data: []byte(`{"appDir":"_app","routes":[],"prerendered":["/only?query"],"prerenderedFiles":{"` + logical + `":"` + physical + `"}}`)}
	build[physical] = &fstest.MapFile{Data: []byte("private crawl artifact")}
	pages, err := NewStaticHandler(build)
	if err != nil {
		t.Fatalf("NewStaticHandler: %v", err)
	}
	static := pages.(*staticHandler)
	if len(static.manifest.Prerendered) != 1 || static.manifest.Prerendered[0] != "/only?query" {
		t.Fatalf("native inventory changed: %v", static.manifest.Prerendered)
	}
	if _, ok := static.prerenderedFiles[logical]; !ok {
		t.Fatalf("native query artifact %q was not indexed", logical)
	}
	if static.prerendered["/only?query"] {
		t.Fatal("private query crawl entry was added to HTTP pathname ownership")
	}

	servedAsFile := ServedAsFile(pages)
	for _, target := range []string{"/only%3Fquery", "/only%3Fquery/"} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			resp := do(t, pages, method, target, nil)
			if resp.StatusCode != http.StatusNotFound {
				t.Errorf("%s %s: status %d, want native static miss 404", method, target, resp.StatusCode)
			}
			if got := body(t, resp); strings.Contains(got, "private crawl artifact") {
				t.Errorf("%s %s exposed private crawl artifact bytes", method, target)
			}
			req := httptest.NewRequest(method, "http://example.test"+target, nil)
			if servedAsFile(req) {
				t.Errorf("ServedAsFile claims private query path %s", target)
			}
		}
	}

	missing := testBuildFS()
	missing["skgo.manifest.json"] = build["skgo.manifest.json"]
	if _, err := NewStaticHandler(missing); err == nil {
		t.Fatal("startup accepted a missing artifact still named by native query inventory")
	}

	cfg := EndpointConfig{
		AppDir:      "_app",
		Prerendered: static.manifest.Prerendered,
		Routes: []ManifestRoute{{
			ID:       "/[...rest]",
			Pattern:  `^(?:\/([^]*))?\/?$`,
			Params:   []ManifestParam{{Name: "rest", Rest: true, Chained: true}},
			Endpoint: &ManifestEndpoint{Methods: []string{"GET"}},
		}},
		manifest: true,
	}
	calls := 0
	endpoints, err := NewEndpoints(cfg, NewEndpoint("/[...rest]", "GET", func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = w.Write([]byte("dynamic wildcard endpoint"))
	}))
	if err != nil {
		t.Fatalf("NewEndpoints: %v", err)
	}
	resp := do(t, endpoints.Intercept(pages), http.MethodGet, "/only%3Fquery", nil)
	if resp.StatusCode != http.StatusOK || body(t, resp) != "dynamic wildcard endpoint" || calls != 1 {
		t.Fatalf("private inventory blocked dynamic endpoint: status %d calls %d", resp.StatusCode, calls)
	}
}

func TestMappedPrerenderedFilesRejectUnsafeMissingAndConflictingMappings(t *testing.T) {
	cases := []struct {
		name     string
		manifest string
		files    map[string]string
		want     string
	}{
		{"absolute logical", `{"appDir":"_app","prerenderedFiles":{"/bad.html":"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000"}}`, map[string]string{"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000": "present"}, "invalid logical prerendered file path"},
		{"traversing logical", `{"appDir":"_app","prerenderedFiles":{"../bad.html":"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000"}}`, map[string]string{"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000": "present"}, "invalid logical prerendered file path"},
		{"unsafe physical", `{"appDir":"_app","prerenderedFiles":{"safe.html":"client/favicon.svg"}}`, nil, "unsafe physical prerendered file path"},
		{"missing physical", `{"appDir":"_app","prerenderedFiles":{"safe.html":"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000"}}`, nil, "reading mapped prerendered file"},
		{"duplicate physical", `{"appDir":"_app","prerenderedFiles":{"one.html":"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000","two.html":"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000"}}`, map[string]string{"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000": "present"}, "same physical file"},
		{"unmapped conflict", `{"appDir":"_app","prerenderedFiles":{"about.html":"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000"}}`, map[string]string{"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000": "mapped"}, "conflicts with prerendered"},
		{"encoded sibling conflict", `{"appDir":"_app","prerenderedFiles":{"about.html.br":"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000"}}`, map[string]string{"prerendered-files/0000000000000000000000000000000000000000000000000000000000000000": "mapped"}, "conflicts with prerendered"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			build := testBuildFS()
			build["skgo.manifest.json"] = &fstest.MapFile{Data: []byte(tc.manifest)}
			for physical, content := range tc.files {
				build[physical] = &fstest.MapFile{Data: []byte(content)}
			}
			if strings.Contains(tc.name, "conflict") {
				build["prerendered/about.html"] = &fstest.MapFile{Data: []byte("ordinary")}
			}
			if _, err := NewStaticHandler(build); err == nil {
				t.Fatal("invalid mapped build was accepted")
			} else if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not identify %q", err, tc.want)
			}
		})
	}
}

// Kit's `builder.compress` writes a `.br` and a `.gz` beside every file it
// compresses. Serving them is the point of writing them.
func TestAPrecompressedVariantIsServedWhenItIsAccepted(t *testing.T) {
	h := newPrerenderedHandler(t)

	cases := []struct {
		accept   string
		encoding string
		want     string
	}{
		{"br, gzip", "br", "brotlied about"},
		{"gzip", "gzip", "gzipped about"},
		{"gzip, deflate", "gzip", "gzipped about"},
		// A client that says it will not take brotli must not be sent brotli.
		// Kit's own static server tests `/(br|brotli)/i` against the whole
		// header and would send it anyway.
		{"br;q=0, gzip", "gzip", "gzipped about"},
		{"identity", "", "<!doctype html><p>about</p>"},
		{"", "", "<!doctype html><p>about</p>"},
	}
	for _, tc := range cases {
		header := http.Header{}
		if tc.accept != "" {
			header.Set("Accept-Encoding", tc.accept)
		}
		resp := do(t, h, http.MethodGet, "/about", header)
		if got := resp.Header.Get("Content-Encoding"); got != tc.encoding {
			t.Errorf("Accept-Encoding %q: Content-Encoding %q, want %q", tc.accept, got, tc.encoding)
		}
		if got := body(t, resp); got != tc.want {
			t.Errorf("Accept-Encoding %q: body %q, want %q", tc.accept, got, tc.want)
		}
		// The content type is the file's own, never the encoding's.
		if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Errorf("Accept-Encoding %q: Content-Type %q, want text/html", tc.accept, ct)
		}
		if got := resp.Header.Get("Vary"); !strings.Contains(got, "Accept-Encoding") {
			t.Errorf("Accept-Encoding %q: Vary %q, want it to name Accept-Encoding", tc.accept, got)
		}
	}
}

// RFC 9110 §8.8.3: a different representation needs a different validator, or a
// cache holding the compressed bytes will serve them to a client that asked for
// the plain ones and matched the same ETag.
func TestEachEncodingHasItsOwnETag(t *testing.T) {
	h := newPrerenderedHandler(t)

	plain := do(t, h, http.MethodGet, "/about", nil).Header.Get("ETag")
	brotli := do(t, h, http.MethodGet, "/about", http.Header{"Accept-Encoding": {"br"}}).Header.Get("ETag")
	if plain == "" || brotli == "" {
		t.Fatalf("missing ETag: plain %q, br %q", plain, brotli)
	}
	if plain == brotli {
		t.Errorf("the compressed and uncompressed representations share the ETag %q", plain)
	}
}

// A file with no compressed sibling is answered without a Vary, because nothing
// about it depends on Accept-Encoding.
func TestAnUncompressedFileDoesNotVary(t *testing.T) {
	h := newPrerenderedHandler(t)

	resp := do(t, h, http.MethodGet, "/favicon.svg", http.Header{"Accept-Encoding": {"br, gzip"}})
	if got := resp.Header.Get("Vary"); got != "" {
		t.Errorf("Vary = %q on a file with only one representation", got)
	}
	if got := resp.Header.Get("Content-Encoding"); got != "" {
		t.Errorf("Content-Encoding = %q on a file with no compressed sibling", got)
	}
}

// An immutable asset keeps its cache-control whichever encoding answers.
func TestAPrecompressedImmutableAssetKeepsItsCacheControl(t *testing.T) {
	h := newPrerenderedHandler(t)

	resp := do(t, h, http.MethodGet, "/_app/immutable/entry/start.DWsVriQH.js",
		http.Header{"Accept-Encoding": {"br"}})
	if got := resp.Header.Get("Content-Encoding"); got != "br" {
		t.Errorf("Content-Encoding = %q, want br", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q", got)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Errorf("Content-Type = %q, want a JavaScript type", ct)
	}
}

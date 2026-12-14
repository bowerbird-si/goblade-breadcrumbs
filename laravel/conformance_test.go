package laravel_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-breadcrumbs"
	adapter "github.com/bowerbird-si/goblade-breadcrumbs/laravel"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type object = map[string]any

type fixtureCase struct {
	ID, Fn, Defs, Routes, Name, Then, View, Shape, Probe string
	Handler, URI, Method, RouteName, RouteURI            string
	Params, With, Views                                  []any
	Items                                                []object
	Trail                                                json.RawMessage
	App                                                  struct {
		Config           object
		HandleExceptions bool
	}
}

type oracleResult struct {
	Out       json.RawMessage `json:"out,omitempty"`
	Exception *exception      `json:"exception,omitempty"`
}
type exception struct {
	Class   string `json:"class"`
	Message string `json:"message"`
}
type divergence struct {
	PHP oracleResult
	Go  oracleResult
}

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatal(err)
	}
}

func TestPHPConformance(t *testing.T) {
	var differences map[string]divergence
	readJSON(t, "../testdata/divergences.json", &differences)
	total := 0
	seen := map[string]bool{}
	for _, group := range []string{"generate", "render", "route", "exceptions", "config", "provider"} {
		var inputs struct {
			Cases  []fixtureCase
			Shapes map[string][]object
		}
		var fixtures struct {
			Cases []struct {
				ID string
				oracleResult
			}
		}
		readJSON(t, "../testdata/cases/"+group+".json", &inputs)
		readJSON(t, "../testdata/conformance/"+group+".json", &fixtures)
		want := make(map[string]oracleResult, len(fixtures.Cases))
		for _, fixture := range fixtures.Cases {
			if _, found := want[fixture.ID]; found {
				t.Fatalf("duplicate PHP fixture %s", fixture.ID)
			}
			want[fixture.ID] = fixture.oracleResult
		}
		for _, c := range inputs.Cases {
			expected, found := want[c.ID]
			if !found || seen[c.ID] {
				t.Fatalf("missing fixture or duplicate input %s", c.ID)
			}
			delete(want, c.ID)
			seen[c.ID] = true
			total++
			t.Run(c.ID, func(t *testing.T) {
				if c.Shape != "" {
					var ok bool
					c.Items, ok = inputs.Shapes[c.Shape]
					if !ok {
						t.Fatalf("unknown trail shape %q", c.Shape)
					}
				}
				if diff, ok := differences[c.ID]; ok {
					assertResult(t, "PHP divergence baseline", expected, diff.PHP)
					expected = diff.Go
					delete(differences, c.ID)
				}
				out, err := runCase(t, c)
				got := oracleResult{}
				if err != nil {
					got.Exception = exceptionOf(t, err)
				} else {
					got.Out, err = json.Marshal(out)
					if err != nil {
						t.Fatal(err)
					}
				}
				assertResult(t, "Go outcome", got, expected)
			})
		}
		if len(want) != 0 {
			t.Fatalf("fixtures without input in %s: %v", group, want)
		}
	}
	if total != 207 || len(differences) != 0 {
		t.Fatalf("replayed %d cases, unused divergence entries: %v", total, differences)
	}
}

func assertResult(t *testing.T, label string, got, want oracleResult) {
	t.Helper()
	if !reflect.DeepEqual(got.Exception, want.Exception) {
		t.Fatalf("%s exception got %+v, want %+v", label, showException(got.Exception), showException(want.Exception))
	}
	decode := func(raw json.RawMessage) any {
		if raw == nil {
			return nil
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		var value any
		must(t, dec.Decode(&value))
		return value
	}
	actual := decode(got.Out)
	expected := decode(want.Out)
	if (got.Out == nil) != (want.Out == nil) || !reflect.DeepEqual(actual, expected) {
		t.Fatalf("%s got %s\nwant %s", label, got.Out, want.Out)
	}
}

func showException(e *exception) exception {
	if e == nil {
		return exception{}
	}
	return *e
}

func exceptionOf(t *testing.T, err error) *exception {
	t.Helper()
	var detail *breadcrumbs.Error
	if !errors.As(err, &detail) || detail == nil {
		// GoBlade exposes callback errors through Is, while Unwrap returns
		// the engine's error kind. Its Message carries the callback message.
		var bladeErr *goblade.Error
		if errors.As(err, &bladeErr) && errors.Is(err, breadcrumbs.ErrUnnamedRoute) {
			return &exception{"Diglactic\\Breadcrumbs\\Exceptions\\UnnamedRouteException", bladeErr.Message}
		}
		t.Fatalf("unexpected error: %v", err)
	}
	class := map[error]string{
		breadcrumbs.ErrDuplicate:    "DuplicateBreadcrumbException",
		breadcrumbs.ErrInvalid:      "InvalidBreadcrumbException",
		breadcrumbs.ErrUnnamedRoute: "UnnamedRouteException",
		breadcrumbs.ErrViewNotSet:   "ViewNotSetException",
	}[detail.Kind]
	if class == "" {
		t.Fatalf("unexpected breadcrumb error: %v", err)
	}
	return &exception{"Diglactic\\Breadcrumbs\\Exceptions\\" + class, detail.Error()}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

const customView = `@if(empty(breadcrumbs))<p>No breadcrumbs</p>
@else()<ul class="crumbs">
        @foreach(crumb in breadcrumbs)            <li>{{ loop.Index }}:{{ crumb.title }}@if(php.boolval(crumb.url)) ({{ crumb.url }})@endif()</li>
        @endforeach()    </ul>
@endif()`

func caseFiles(c fixtureCase) fstest.MapFS {
	files := fstest.MapFS{
		"crumbs.blade.html":     {Data: []byte(customView)},
		"page.blade.html":       {Data: []byte("<main>@breadcrumbs_render()</main>\n")},
		"static.blade.html":     {Data: []byte("<main>@breadcrumbs_render()</main>\n")},
		"layout.blade.html":     {Data: []byte("<html><body>@yield('crumbs')</body></html>\n")},
		"section.blade.html":    {Data: []byte("@extends('layout')@section('crumbs')    @breadcrumbs_render()\n\n@endsection")},
		"errors/404.blade.html": {Data: []byte("<main status=\"not-found\">@breadcrumbs_render()</main>\n")},
		"loop.blade.html":       {Data: []byte("<ul>@foreach(crumb in breadcrumbs_generate('home'))<li>{{ crumb.title }}</li>@endforeach()</ul>\n")},
	}
	if c.App.Config["view.paths"] != nil {
		files["vendor/breadcrumbs/bootstrap5.blade.html"] = &fstest.MapFile{
			Data: []byte("<nav data-override=\"bootstrap5\">@foreach(crumb in breadcrumbs){{ crumb.title }}|@endforeach()</nav>\n"),
		}
	}
	return files
}

type pageKey struct{}

func runCase(t *testing.T, c fixtureCase) (any, error) {
	files := caseFiles(c)
	loader := goblade.ChainLoader([]goblade.Loader{goblade.FSLoader(files)}, map[string]goblade.Loader{"breadcrumbs": breadcrumbs.Views()})
	b := breadcrumbs.New(goblade.WithLoader(loader))
	configureCase(b, c.App.Config)
	registerDefinitions(t, b, c.Defs)
	if c.Fn == "get" {
		return runRequest(t, b, files, c)
	}
	ctx := context.Background()
	engine := goblade.New(append([]goblade.Option{goblade.WithLoader(loader)}, b.BladeOptions()...)...)
	renderPage := func(view string) (string, error) {
		return engine.Render(view, nil, goblade.WithContext(ctx))
	}
	params := c.Params
	if c.Items != nil {
		params = []any{c.Items}
	}
	switch c.Fn {
	case "generate":
		return b.Generate(ctx, c.Name, params...)
	case "exists":
		return b.Exists(ctx, c.Name), nil
	case "render":
		return b.View(ctx, c.View, c.Name, params...)
	case "render-default":
		return b.Render(ctx, c.Name, params...)
	case "render-trail-object":
		return engine.RenderString("@include(view, {breadcrumbs: php.json_decode(trail)})", object{"view": c.View, "trail": string(c.Trail)})
	case "view":
		return renderPage(c.View)
	case "set-current-route", "set-current-route-clear":
		ctx = breadcrumbs.WithRoute(ctx, breadcrumbs.Route{})
		must(t, b.SetCurrentRoute(ctx, c.Name, params...))
		if c.Fn == "set-current-route-clear" {
			must(t, b.ClearCurrentRoute(ctx))
		}
		switch c.Then {
		case "current":
			return b.Current(ctx)
		case "render":
			return b.Render(ctx, "", c.With...)
		case "view":
			return renderPage(c.View)
		default:
			return b.Generate(ctx, "", c.With...)
		}
	case "exceptions":
		return exceptionProbe(t, b, ctx, c)
	case "config":
		return configProbe(t, b, ctx, c)
	case "provider":
		return providerProbe(t, b, ctx, files, c)
	default:
		t.Fatalf("unknown case function %q", c.Fn)
		return nil, nil
	}
}

func configureCase(b *breadcrumbs.Breadcrumbs, values object) {
	if len(values) == 0 {
		return
	}
	cfg := b.Config()
	for k, v := range values {
		switch k {
		case "breadcrumbs.view":
			cfg.View = v.(string)
		case "breadcrumbs.unnamed-route-exception":
			cfg.UnnamedRouteException = v.(bool)
		case "breadcrumbs.missing-route-bound-breadcrumb-exception":
			cfg.MissingRouteBoundBreadcrumbException = v.(bool)
		case "breadcrumbs.invalid-named-breadcrumb-exception":
			cfg.InvalidNamedBreadcrumbException = v.(bool)
		}
	}
	b.SetConfig(cfg)
}

func exceptionProbe(t *testing.T, b *breadcrumbs.Breadcrumbs, ctx context.Context, c fixtureCase) (any, error) {
	noop := func(*breadcrumbs.Trail, ...any) error { return nil }
	switch c.Probe {
	case "duplicate":
		must(t, b.For("duplicate", noop))
		return nil, b.For("duplicate", noop)
	case "render":
		return b.Render(ctx, c.Name)
	case "base":
		must(t, b.For("duplicate", noop))
		dup := b.For("duplicate", noop)
		_, invalid := b.Generate(ctx, "x")
		_, unnamed := b.Generate(breadcrumbs.WithRoute(ctx, breadcrumbs.Route{Method: "GET", URI: "/x"}), "")
		_, routeBound := b.Generate(ctx, "")
		cfg := b.Config()
		cfg.View = ""
		b.SetConfig(cfg)
		_, noView := b.Render(ctx, "x")

		// Check the common structured type and sentinel of each failure.
		result := object{}
		for key, pair := range map[string]struct{ err, kind error }{
			"duplicate": {dup, breadcrumbs.ErrDuplicate}, "invalid": {invalid, breadcrumbs.ErrInvalid},
			"unnamed-route": {unnamed, breadcrumbs.ErrUnnamedRoute}, "view-not-set": {noView, breadcrumbs.ErrViewNotSet},
		} {
			var e *breadcrumbs.Error
			result[key] = errors.Is(pair.err, pair.kind) && errors.As(pair.err, &e)
		}
		var named, bound *breadcrumbs.Error
		result["route-bound-flag"] = errors.As(invalid, &named) && errors.As(routeBound, &bound) && !named.RouteBound && bound.RouteBound
		result["invalid-message"] = invalid.Error()
		return result, nil
	default:
		t.Fatalf("unknown exception probe %q", c.Probe)
		return nil, nil
	}
}

func configProbe(t *testing.T, b *breadcrumbs.Breadcrumbs, ctx context.Context, c fixtureCase) (any, error) {
	switch c.Probe {
	case "defaults":
		cfg := b.Config()
		return object{
			"view": cfg.View, "unnamed-route-exception": cfg.UnnamedRouteException,
			"missing-route-bound-breadcrumb-exception": cfg.MissingRouteBoundBreadcrumbException,
			"invalid-named-breadcrumb-exception":       cfg.InvalidNamedBreadcrumbException,
		}, nil
	case "runtime-view":
		cfg := b.Config()
		cfg.View = c.View
		b.SetConfig(cfg)
		return b.Render(ctx, c.Name)
	case "generate", "generator-binding":
		custom := c.App.Config["breadcrumbs.generator-class"] != nil
		if custom {
			b.SetGenerator(func(context.Context, breadcrumbs.Definitions, string, ...any) ([]breadcrumbs.Crumb, error) {
				return []breadcrumbs.Crumb{{Title: "custom-generator"}}, nil
			})
		}
		if c.App.Config["breadcrumbs.manager-class"] != nil {
			must(t, b.For("sample", push("custom-manager", "")))
		} else {
			must(t, b.For("sample", push("default-generator", "")))
		}
		crumbs, err := b.Generate(ctx, "sample")
		titles := make([]string, len(crumbs))
		for i, crumb := range crumbs {
			titles[i] = crumb.Title
		}
		return titles, err
	case "render", "exists":
		registerFileEquivalents(t, b, c.App.Config["breadcrumbs.files"])
		if c.Probe == "exists" {
			return b.Exists(ctx, c.Name), nil
		}
		return b.Render(ctx, c.Name)
	case "deferred":
		before := b.Exists(ctx, "lazy")
		must(t, b.For("lazy", push("Loaded", "")))
		return object{"before_registration": before, "after_registration": b.Exists(ctx, "lazy")}, nil
	default:
		t.Fatalf("unknown config probe %q", c.Probe)
		return nil, nil
	}
}

// Each configured PHP input file has an equivalent explicit Go registration.
// The absent setting loads nothing, as in a fresh Go application.
func registerFileEquivalents(t *testing.T, b *breadcrumbs.Breadcrumbs, input any) {
	t.Helper()
	var files []any
	switch value := input.(type) {
	case []any:
		files = value
	case string:
		files = []any{value}
	}
	for _, file := range files {
		switch file {
		case "{base}/routes/breadcrumbs.php":
			must(t, b.For("single-file-test", push("Loaded", "")))
		case "{base}/breadcrumbs/one.php":
			must(t, b.For("multiple-file-test", afterParent("parent", push("Loaded", ""))))
		case "{base}/breadcrumbs/two.php":
			must(t, b.For("parent", push("Parent", "")))
		default:
			t.Fatalf("unknown definitions file %v", file)
		}
	}
}

func providerProbe(t *testing.T, b *breadcrumbs.Breadcrumbs, ctx context.Context, files fstest.MapFS, c fixtureCase) (any, error) {
	switch c.Probe {
	case "views":
		exists := object{}
		for _, name := range c.Views {
			exists["breadcrumbs::"+name.(string)] = breadcrumbs.Views().Exists(name.(string))
		}
		return exists, nil
	case "publish":
		// The package exposes its source through a loader. Application
		// overrides live in the app view filesystem.
		_, err := breadcrumbs.Views().Load("bootstrap5")
		return object{"loader_has_view": err == nil}, nil
	case "alias":
		must(t, b.For("alias", push("Alias", "/alias")))
		return b.Render(ctx, "alias")
	case "render":
		var extraPkg framework.Package
		switch c.ID {
		case "other-package", "child-provider":
			extraPkg = packageFunc(func(*framework.Registrar) error {
				return b.For("home", push("Home", "/"))
			})
		}
		opts := framework.Options{
			Routes: framework.Routes{Web: func(rt *routing.Router, _ *config.Config) {
				rt.Get("/", func(r *web.Request) *web.Response {
					html, err := adapter.Render(r, "home")
					if err != nil {
						return web.Fail(err)
					}
					return web.HTML(html)
				})
			}},
		}
		if extraPkg != nil {
			opts.Packages = []framework.Package{extraPkg}
		} else {
			opts.Register = func(*framework.Registrar) error {
				return b.For("home", push("Home", "/"))
			}
		}
		app := openApp(t, b, files, opts)
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/", nil))
		if w.Code != 200 {
			t.Fatalf("provider returned %d: %s", w.Code, w.Body)
		}
		return w.Body.String(), nil
	default:
		t.Fatalf("unknown provider probe %q", c.Probe)
		return nil, nil
	}
}

type packageFunc func(*framework.Registrar) error

func (fn packageFunc) Register(app *framework.Registrar) error { return fn(app) }

func openApp(t *testing.T, b *breadcrumbs.Breadcrumbs, files fstest.MapFS, options framework.Options) *framework.App {
	t.Helper()
	options.Env = config.NewEnv(map[string]string{
		"APP_BASE_PATH": t.TempDir(), "APP_ENV": "production", "APP_URL": "http://localhost",
		"SESSION_DRIVER": "memory",
	})
	options.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	options.Packages = append([]framework.Package{adapter.Package(b, blade.WithFS(files))}, options.Packages...)
	options.Middleware = func(m *framework.Middleware, _ *config.Config) {
		m.Remove(middleware.EncryptCookies{})
		m.Replace(middleware.TrustHosts{Hosts: []string{"localhost", "*.example.com"}})
	}
	app, err := framework.New(options)
	must(t, err)
	t.Cleanup(func() { must(t, app.Close()) })
	return app
}

func runRequest(t *testing.T, b *breadcrumbs.Breadcrumbs, files fstest.MapFS, c fixtureCase) (any, error) {
	var failure error
	handler := func(r *web.Request) *web.Response {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		ctx := context.WithValue(r.Context(), pageKey{}, page)
		r = r.WithContext(ctx)
		body, err := routeAction(r, b, c)
		if err != nil {
			failure = err
			return web.Fail(err)
		}
		return web.HTML(body)
	}
	options := framework.Options{
		Routes: framework.Routes{Web: func(rt *routing.Router, _ *config.Config) {
			switch c.Routes {
			case "home":
				rt.Get("/", handler).Name("home")
			case "page":
				if c.ID != "route-json-ld-without-capture" {
					rt.Get("/page/{id}", handler).Name("page")
				}
			case "unnamed":
				rt.Get(c.RouteURI, handler)
			case "named":
				rt.Get(c.RouteURI, handler).Name(c.RouteName)
			case "view":
				route := rt.Get(c.RouteURI, func(r *web.Request) *web.Response {
					body, err := blade.Render(r, "static", nil)
					if err != nil {
						failure = err
						return web.Fail(err)
					}
					return web.HTML(body)
				})
				if c.RouteName != "" {
					route.Name(c.RouteName)
				}
			case "items":
				rt.Get("/items/{a}/{b}", handler).Name("items")
			case "opt":
				rt.Get("/opt/{a?}/{b?}", handler).Name("opt")
			case "domain":
				rt.Domain("{account}.example.com").Get("/d/{id}", handler).Name("domain")
			case "bound-explicit", "bound-implicit":
				rt.Get("/post/{post}", handler).Name("bound")
			case "fallback":
				rt.Fallback(handler)
			case "shared":
				rt.Get("/first", handler).Name("first")
				rt.Get("/second", handler).Name("second")
			default:
				t.Fatalf("unknown route set %q", c.Routes)
			}
		}},
		Errors: web.Errors{Render: func(r *web.Request, err error) *web.Response {
			if !c.App.HandleExceptions || web.StatusOf(err) != 404 {
				return nil
			}
			body, renderErr := blade.Render(adapter.WithRequest(r), "errors.404", nil)
			if renderErr != nil {
				failure = renderErr
				return nil
			}
			return web.HTML(body).WithStatus(404)
		}},
	}
	if c.ID == "route-json-ld-without-capture" {
		options.Routes.Bare = func(rt *routing.Router, _ *config.Config) {
			rt.Get("/page/{id}", handler).Name("page")
		}
	}
	app := openApp(t, b, files, options)
	uri := c.URI
	if strings.HasPrefix(uri, "/") {
		uri = "http://localhost" + uri
	}
	uri, _, _ = strings.Cut(uri, "#")
	method := c.Method
	if method == "" {
		method = http.MethodGet
	}
	w := httptest.NewRecorder()
	app.ServeHTTP(w, httptest.NewRequest(method, uri, nil))
	if failure != nil {
		return nil, failure
	}
	return object{"status": w.Code, "body": w.Body.String()}, nil
}

func routeAction(r *web.Request, b *breadcrumbs.Breadcrumbs, c fixtureCase) (string, error) {
	jsonBody := func(value any, err error) (string, error) {
		if err != nil {
			return "", err
		}
		// Laravel PHP's JSON response escapes slashes but leaves ampersands.
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(value); err != nil {
			return "", err
		}
		return strings.ReplaceAll(strings.TrimSuffix(buf.String(), "\n"), "/", "\\/"), nil
	}
	switch c.Handler {
	case "view":
		return b.View(r, c.View, "")
	case "view-list":
		return adapter.View(r, c.View, "list", c.Items)
	case "generate":
		return jsonBody(b.Generate(r, ""))
	case "exists":
		return jsonBody(object{"exists": b.Exists(r, "")}, nil)
	case "exists-home":
		return jsonBody(object{"exists": b.Exists(r, "home")}, nil)
	case "current":
		crumb, err := b.Current(r)
		if crumb == nil {
			return jsonBody(object{}, err)
		}
		return jsonBody(crumb, err)
	case "current-title":
		crumb, err := b.Current(r)
		if err != nil {
			return "", err
		}
		return crumb.Title, nil
	case "override-set", "override-clear", "override-discard":
		if err := b.SetCurrentRoute(r, "home"); err != nil {
			return "", err
		}
		if c.Handler == "override-clear" {
			if err := b.ClearCurrentRoute(r); err != nil {
				return "", err
			}
		}
		if c.Handler == "override-discard" {
			return jsonBody(b.Generate(r, "", "ignored"))
		}
		return b.Render(r, "")
	case "override-params":
		if err := b.SetCurrentRoute(r, "sample", 1, 2); err != nil {
			return "", err
		}
		return b.Render(r, "")
	case "", "render":
		return b.Render(r, "")
	default:
		return "", fmt.Errorf("unknown handler %q", c.Handler)
	}
}

func TestLaravelBladeOption(t *testing.T) {
	b := breadcrumbs.New()
	registerDefinitions(t, b, "page")
	files := fstest.MapFS{"page.blade.html": {Data: []byte("@breadcrumbs_render()")}}
	app, err := framework.New(framework.Options{
		Env: config.NewEnv(map[string]string{
			"APP_BASE_PATH": t.TempDir(), "APP_URL": "http://localhost", "APP_ENV": "production",
		}),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Packages: []framework.Package{
			blade.Package(blade.WithFS(files), blade.WithNamespace("breadcrumbs", breadcrumbs.Views()), adapter.BladeOption(b)),
		},
		Routes: framework.Routes{Bare: func(rt *routing.Router, _ *config.Config) {
			rt.Get("/page/{id}", func(r *web.Request) *web.Response {
				return blade.View(r, "page", nil).ToResponse()
			}).Name("page").Middleware(web.MiddlewareFunc(adapter.CaptureRoute))
		}},
	})
	must(t, err)
	t.Cleanup(func() { must(t, app.Close()) })
	w := httptest.NewRecorder()
	app.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/page/7", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Page 7</li>") {
		t.Fatalf("got %d %q", w.Code, w.Body)
	}
}

func TestJSONLDCanonicalFullURL(t *testing.T) {
	b := breadcrumbs.New()
	must(t, b.For("root", push("Now", "")))
	app := openApp(t, b, fstest.MapFS{}, framework.Options{
		Routes: framework.Routes{Web: func(rt *routing.Router, _ *config.Config) {
			rt.Get("/", func(r *web.Request) *web.Response {
				html, err := adapter.View(r, "breadcrumbs::json-ld", "")
				if err != nil {
					return web.Fail(err)
				}
				return web.HTML(html)
			}).Name("root")
		}},
	})
	for _, tc := range []struct{ uri, wantID string }{
		{"http://localhost/", `"@id":"http:\/\/localhost"`},
		{"http://localhost/?z=1&a=2", `"@id":"http:\/\/localhost\/?a=2&z=1"`},
	} {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest("GET", tc.uri, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), tc.wantID) {
			t.Fatalf("%s: got %d %s, want %s", tc.uri, w.Code, w.Body.String(), tc.wantID)
		}
	}
}

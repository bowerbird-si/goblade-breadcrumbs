// Package laravel installs PHP's breadcrumb manager and views in Laravel for Go.
package laravel

import (
	"context"
	"net/url"
	"slices"
	"strings"

	"github.com/bowerbird-si/goblade-breadcrumbs"
	bladeapp "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/web"
)

// BladeOption attaches PHP's template helpers to an existing Blade
// installation. Also pass bladeapp.WithNamespace("breadcrumbs", breadcrumbs.Views())
// and add CaptureRoute to the relevant route stacks.
func BladeOption(manager *breadcrumbs.Breadcrumbs) bladeapp.Option {
	return bladeapp.WithExtensions(manager.BladeOptions()...)
}

// Package registers the manager, Blade views and CaptureRoute on the Web and
// API stacks, as PHP's ServiceProvider does. A nil manager creates a new one
// at registration time. Pass Blade options such as bladeapp.WithFS for app views.
func Package(manager *breadcrumbs.Breadcrumbs, opts ...bladeapp.Option) framework.Package {
	return registration{manager, slices.Clone(opts)}
}

type registration struct {
	manager *breadcrumbs.Breadcrumbs
	opts    []bladeapp.Option
}

func (p registration) Register(app *framework.Registrar) error {
	b := p.manager
	if b == nil {
		b = breadcrumbs.New()
	}
	opts := append([]bladeapp.Option{bladeapp.WithNamespace("breadcrumbs", breadcrumbs.Views()), BladeOption(b)}, p.opts...)
	if err := bladeapp.Package(opts...).Register(app); err != nil {
		return err
	}
	app.Services(b)
	app.Middleware(func(m *framework.Middleware) {
		m.Web.Append(web.MiddlewareFunc(CaptureRoute))
		m.API.Append(web.MiddlewareFunc(CaptureRoute))
	})
	return nil
}

// From returns the manager registered by Package in the given application.
func From(ctx context.Context) *breadcrumbs.Breadcrumbs {
	return framework.ServicesOf[*breadcrumbs.Breadcrumbs](ctx)
}

// CaptureRoute records PHP's current route in a request-local context. Add
// web.MiddlewareFunc(CaptureRoute) to a bare route, or call WithRequest in a
// handler when its route stack does not capture breadcrumbs.
func CaptureRoute(r *web.Request, next web.Next) *web.Response {
	return next(WithRequest(r))
}

// WithRequest captures the matched route in a copy of r. Use it for routes
// without CaptureRoute, including an application-owned 404 handler.
func WithRequest(r *web.Request) *web.Request {
	route := r.Route()
	method := r.Method
	if len(route.Methods) > 0 {
		method = route.Methods[0]
	}
	params := make([]any, 0)
	for _, pattern := range []string{route.Domain, route.URI} {
		for _, name := range parameterNames(pattern) {
			var value any
			if captured := r.PathValue(name); captured != "" {
				value = captured
			}
			params = append(params, value)
		}
	}
	ctx := breadcrumbs.WithRoute(r.Context(), breadcrumbs.Route{
		Name: route.Name, Method: method, URI: route.URI, Params: params, FullURL: canonicalFullURL(r.FullURL()),
	})
	return r.WithContext(rendererContext(bladeapp.WithRequest(ctx, r)))
}

// Render renders PHP's configured view through the application's Blade
// installation, for example laravel.Render(r, "home").
func Render(ctx context.Context, name string, params ...any) (string, error) {
	return From(ctx).Render(rendererContext(ctx), name, params...)
}

// View renders a trail in the given Blade view, like PHP's Breadcrumbs::view.
func View(ctx context.Context, view, name string, params ...any) (string, error) {
	return From(ctx).View(rendererContext(ctx), view, name, params...)
}

func rendererContext(ctx context.Context) context.Context {
	if r, ok := ctx.(*web.Request); ok {
		ctx = breadcrumbs.WithFullURL(bladeapp.WithRequest(ctx, r), canonicalFullURL(r.FullURL()))
	}
	return breadcrumbs.WithRenderer(ctx, func(ctx context.Context, name string, data map[string]any) (string, error) {
		return bladeapp.Render(ctx, name, data)
	})
}

func canonicalFullURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if u.RawQuery != "" {
		if q, err := url.ParseQuery(u.RawQuery); err == nil {
			u.RawQuery = q.Encode()
		}
	} else if u.Path == "/" {
		u.Path = ""
	}
	return u.String()
}

func parameterNames(pattern string) []string {
	var names []string
	for {
		_, rest, found := strings.Cut(pattern, "{")
		if !found {
			return names
		}
		name, tail, found := strings.Cut(rest, "}")
		if !found {
			return names
		}
		name, _, _ = strings.Cut(name, ":")
		name = strings.TrimSuffix(strings.TrimSuffix(name, "..."), "?")
		if name != "" && name != "$" {
			names = append(names, name)
		}
		pattern = tail
	}
}

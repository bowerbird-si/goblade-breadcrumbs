package breadcrumbs

import (
	"context"
	"slices"
	"sync"
)

// NotFound is the definition name used when PHP has no matched route.
const NotFound = "errors.404"

// Route carries PHP's current route name, URI pattern and ordered parameters.
// An empty URI and name represent an unmatched route. FullURL may be set
// even without a match, for example on a 404 response.
type Route struct {
	Name    string
	Method  string
	URI     string
	Params  []any
	FullURL string
}

type routeKey struct{}
type routeScope struct {
	route    Route
	mu       sync.RWMutex
	override *Route
}

// WithRoute starts a request-local scope for PHP's current route and its
// override. Call it once for each request or isolated command.
func WithRoute(ctx context.Context, route Route) context.Context {
	route.Params = slices.Clone(route.Params)
	return context.WithValue(ctx, routeKey{}, &routeScope{route: route})
}

// SetCurrentRoute overrides the route used by route-bound calls until
// ClearCurrentRoute runs, as PHP's Breadcrumbs::setCurrentRoute does.
func (b *Breadcrumbs) SetCurrentRoute(ctx context.Context, name string, params ...any) error {
	scope, _ := ctx.Value(routeKey{}).(*routeScope)
	if scope == nil {
		return &Error{Kind: ErrRouteScope}
	}
	scope.mu.Lock()
	defer scope.mu.Unlock()
	scope.override = &Route{Name: name, Params: slices.Clone(params)}
	return nil
}

// ClearCurrentRoute restores the captured route, like PHP's clearCurrentRoute.
func (b *Breadcrumbs) ClearCurrentRoute(ctx context.Context) error {
	scope, _ := ctx.Value(routeKey{}).(*routeScope)
	if scope == nil {
		return &Error{Kind: ErrRouteScope}
	}
	scope.mu.Lock()
	defer scope.mu.Unlock()
	scope.override = nil
	return nil
}

func currentRoute(ctx context.Context) (Route, error) {
	if scope, _ := ctx.Value(routeKey{}).(*routeScope); scope != nil {
		scope.mu.RLock()
		defer scope.mu.RUnlock()
		if scope.override != nil {
			return *scope.override, nil
		}
		if scope.route.Name != "" {
			return scope.route, nil
		}
		if scope.route.URI != "" {
			return Route{}, &Error{Kind: ErrUnnamedRoute, Method: scope.route.Method, URI: scope.route.URI, RouteBound: true}
		}
	}
	return Route{Name: NotFound}, nil
}

type urlKey struct{}

// WithFullURL supplies PHP's Request::fullUrl() for JSON-LD without starting a
// route scope. Use it when rendering from a request outside the route stack.
func WithFullURL(ctx context.Context, fullURL string) context.Context {
	return context.WithValue(ctx, urlKey{}, fullURL)
}

func fullURL(ctx context.Context) string {
	if url, ok := ctx.Value(urlKey{}).(string); ok {
		return url
	}
	if scope, _ := ctx.Value(routeKey{}).(*routeScope); scope != nil && scope.route.FullURL != "" {
		return scope.route.FullURL
	}
	return "http://localhost"
}

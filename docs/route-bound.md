# Route-bound breadcrumbs

A route-bound call uses the current Laravel route name and its parameters. Set a name with the router's `.Name("posts.show")` and register the same name with `b.For`.

## Capture the route

`crumbapp.Package(b)` adds capture to the Web and API groups. Add `web.MiddlewareFunc(crumbapp.CaptureRoute)` to a bare route, or pass `crumbapp.WithRequest(r)` into a handler or Blade renderer when capture is needed outside those groups.

Call `b.Generate(r, "")`, `crumbapp.Render(r, "")`, or `@breadcrumbs_render()` to use the captured match. The adapter supplies the domain parameters first, followed by path parameters in pattern order. A missing optional parameter supplies nil. A parameter such as `{post:slug}` supplies the matched string. Load the object in a callback or pass it to a named call.

## Missing routes and definitions

| Request | Route-bound outcome |
| --- | --- |
| No route matched | Looks for `errors.404` |
| The matched route has no name | Returns `ErrUnnamedRoute` |
| A route or one of its parents has no definition | Returns `ErrInvalid` with `RouteBound` set |

The [exception switches](reference.md#configuration) can make the last two cases return an empty trail. `Exists` reports whether a named definition is available and does not run it.

## Override the route

Call `b.SetCurrentRoute(r, "posts.show", post)` inside a captured request, then call `b.ClearCurrentRoute(r)` to restore the captured match. Named calls keep using their own names and arguments. Outside an HTTP request, use `breadcrumbs.WithRoute` to create a scope before setting an override. The scope lasts as long as its context and is local to the request or command that created it.

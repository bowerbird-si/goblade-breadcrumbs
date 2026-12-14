# Troubleshooting

Start by checking whether the call uses a definition name or the current route. Generate the same trail in Go to distinguish a definition failure from a template failure.

## The trail fails

- `ErrInvalid` names the missing definition. Check the requested name and each `Parent` call. Inspect `RouteBound` on the structured error to see which configuration switch applies.
- A missing `errors.404` definition means no match was captured. Register that trail for an actual 404, or check the middleware group for a valid route.
- `ErrUnnamedRoute` gives the method and URI pattern. Name the route or select a trail explicitly.
- `ErrDuplicate` means registration ran twice or two packages used the same name.
- `ErrCycle`, `ErrDepth`, and `ErrBudget` point to an active cycle or trail bound. Check parent references and how many links the callbacks add.

## The view fails

- `ErrViewNotSet` indicates an empty or zero default view. Change `b.Config().View` through `SetConfig`, or select a view explicitly.
- An unknown helper means the engine needs `b.BladeOptions()` or `crumbapp.BladeOption(b)`. Register the `breadcrumbs` namespace on an existing Laravel Blade package.
- A GoBlade resource error can come from nested views that repeatedly invoke a breadcrumb directive. Keep breadcrumb markup in a partial that terminates the render.
- A JSON-LD render error can come from an unsupported value in `image`. Use a JSON-compatible value.
- Extra blank lines are part of the upstream HTML. Override the template if your application needs different spacing.

## The result is unexpected

An empty trail renders no HTML in the bundled navigation views. Verify that the definition pushes a crumb and check the exception switches. An override requires a scope created by capture or `WithRoute`, and only calls that select the current route use it. If JSON-LD falls back to localhost, supply the request URL through capture, the Laravel `View` or `Render` wrapper, or `WithFullURL`.

# Reference

The root package is `breadcrumbs`. The Laravel adapter is available at the module's `/laravel` import path.

## Configuration

| Go field | Default | Behavior |
| --- | --- | --- |
| `View` | `breadcrumbs::bootstrap5` | Default view for `Render`. Empty or `"0"` returns `ErrViewNotSet`. |
| `UnnamedRouteException` | `true` | A matched route without a name fails. When false it returns an empty trail. |
| `MissingRouteBoundBreadcrumbException` | `true` | A missing route-bound definition or parent fails. When false it returns an empty trail. |
| `InvalidNamedBreadcrumbException` | `true` | A missing explicitly named definition or parent fails. When false it returns an empty trail. |

Start with `DefaultConfig()` or `b.Config()` and apply a complete configuration with `b.SetConfig(cfg)`.

## Calls

| Go call | Result |
| --- | --- |
| `New(opts...)` | An application manager and standalone GoBlade renderer |
| `For(name, definition)` | A definition registration |
| `Before(hook)`, `After(hook)` | A hook appended to the corresponding list |
| `Exists(ctx, name)` | Whether the definition exists |
| `Generate(ctx, name, params...)` | A slice of crumbs |
| `View(ctx, view, name, params...)` | Rendered HTML from the specified view |
| `Render(ctx, name, params...)` | Rendered HTML from the configured view |
| `Current(ctx)` | The last eligible crumb for the current route, or nil |
| `SetCurrentRoute(ctx, name, params...)`, `ClearCurrentRoute(ctx)` | A request-local override and its reset |
| `Macro(name, fn)`, `CallMacro(ctx, name, params...)` | Register or call an application function on this manager |
| `HasMacro(name)`, `FlushMacros()` | Check for a macro or remove all of this manager's macros |

Go calls use an empty name for the current route. `Trail.Parent` expands another definition with the arguments you provide.

## Blade helpers

| Template call | Result |
| --- | --- |
| `@breadcrumbs_render(name, ...)` | Render the configured view |
| `@breadcrumbs_view(view, name, ...)` | Render the selected view |
| `breadcrumbs_generate(name, ...)` | Return the flattened trail |
| `breadcrumbs_exists(name)` | Test whether a definition exists |
| `breadcrumbs_current()` | Return the current crumb |

Omit the name for route-bound calls. Use `nil` for an explicit omitted name. The rendering directives render within GoBlade's active view state and budget.

## Errors

Use `errors.Is` with a sentinel or `errors.As` with `*breadcrumbs.Error` to examine direct manager errors. GoBlade exposes callback sentinels through `errors.Is`.

| Sentinel | Cause |
| --- | --- |
| `ErrDuplicate` | The name is already registered |
| `ErrInvalid` | The requested definition or parent is missing |
| `ErrUnnamedRoute` | A matched route has no name |
| `ErrViewNotSet` | The default view is empty or `"0"` |
| `ErrCycle`, `ErrDepth`, `ErrBudget` | Generation hit a recursion or resource bound |
| `ErrRouteScope` | A route override has no captured context |
| `ErrMacro` | The macro is missing |
| `ErrArgument` | An invalid name, argument, or callback was supplied |

# Migrating from PHP

Replace the PHP facade with a Go manager passed through application setup. Definitions are Go callbacks. The route name and breadcrumb name still match in Laravel for Go.

| PHP | Go |
| --- | --- |
| `Breadcrumbs::for('home', $callback)` | `b.For("home", callback)` |
| `Breadcrumbs::generate('about')` | `b.Generate(ctx, "about")` |
| `Breadcrumbs::generate()` | `b.Generate(ctx, "")` |
| `Breadcrumbs::view('crumbs', 'about')` | `b.View(ctx, "crumbs", "about")` |
| `Breadcrumbs::render()` | `b.Render(ctx, "")` |
| `Breadcrumbs::current()` | `b.Current(ctx)` |
| `$trail->parent('home')` | `t.Parent("home")` |
| `$trail->push('Home', '/')` | `t.PushLink("Home", "/")` |
| `{{ Breadcrumbs::render() }}` | `@breadcrumbs_render()` |
| `{{ Breadcrumbs::view('crumbs') }}` | `@breadcrumbs_view('crumbs')` |

## Definitions and setup

Install `crumbapp.Package(b)` explicitly. Register definitions during application setup or from a package that receives the same manager. Replace config and view publishing with `SetConfig` and templates under the application's Blade root. Compose other services with the manager and use `SetGenerator` to replace generation. Register macro functions individually and call them using `CallMacro`.

Use nonempty definition names. For an override, call `SetCurrentRoute` in a request or in a context you initialized with `WithRoute`. Automatic route inputs are path and domain strings. If you have a model instance, pass it in a named call or an override.

## Output and errors

The seven bundled HTML views replay the PHP output byte for byte. Go maps preserve literal string keys, including numeric strings, and have no insertion order. JSON-LD escapes angle brackets, sorts Go map keys in image data, and returns a render error for unsupported JSON values. Request URL fallbacks use the captured URL or the supplied `WithFullURL` value outside a request.

Use sentinel and structured errors instead of PHP exception classes and Ignition metadata. Fallback routes report the pattern registered by Laravel for Go. Trail limits stop circular and expansive generation. See [the parity matrix](../parity.toml) for individual abilities and their conformance cases.

# Views

The embedded views are rendered by GoBlade. HTML views echo titles and URLs as escaped text and render an empty string when the trail is empty.

| View | Output |
| --- | --- |
| `breadcrumbs::bootstrap5` | Bootstrap breadcrumb list with `aria-current="page"` |
| `breadcrumbs::bootstrap4` | Bootstrap breadcrumb list with an `active` item |
| `breadcrumbs::bulma` | Bulma navigation, with a link for the last item when it has a URL |
| `breadcrumbs::foundation6` | Foundation 6 list with current and disabled states |
| `breadcrumbs::materialize` | Materialize navigation, with spans for unlinked items |
| `breadcrumbs::tailwind` | Tailwind navigation with slash separators |
| `breadcrumbs::uikit` | UIkit list with current and disabled items |
| `breadcrumbs::json-ld` | A schema.org `BreadcrumbList` script |

## Choose a view

Use `b.View(ctx, "breadcrumbs::tailwind", "home")` or `@breadcrumbs_view('breadcrumbs::tailwind', 'home')` to select a view per call. To change the default, read `cfg := b.Config()`, set `cfg.View`, and apply it with `b.SetConfig(cfg)`.

## Make or override a view

In Laravel for Go, add your own view under `resources/blade` or to the filesystem passed to `bladeapp.WithFS`. In GoBlade v0.10.0, debug mode (`APP_DEBUG=true`) reads from the live `resources/blade` directory on disk even when `bladeapp.WithFS` is supplied. A file at `vendor/breadcrumbs/bootstrap5.blade.html` inside the active view root overrides the bundled Bootstrap 5 view. For a standalone manager, use `goblade.WithPrependedLoader` with your own loader to give it priority over the bundled templates.

The view receives `breadcrumbs`, a list of crumb objects with the fields `title`, `url`, and any custom data.

```blade
<ol>
@foreach (crumb in breadcrumbs)
    <li>{{ crumb.title }}</li>
@endforeach
</ol>
```

## JSON-LD

Pass `image` through custom crumb data to include it in the item. Missing or PHP-falsy URLs use the full captured request URL, including its query string. A standalone render without a captured URL defaults to `http://localhost`. Supply a different URL with `breadcrumbs.WithFullURL(ctx, fullURL)`. JSON-LD escapes angle brackets as `\u003C` and `\u003E`. A value that cannot be JSON-encoded, such as a non-finite floating point number, fails the view.

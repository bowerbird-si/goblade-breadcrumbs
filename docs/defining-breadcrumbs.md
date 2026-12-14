# Defining breadcrumbs

Register one callback for each page or route. Go passes the trail builder and the parameters supplied by the caller or captured from the request.

## Add a breadcrumb

Use `t.Push("Archive")` for text or `t.PushLink("Archive", "/archive")` for a link. Use `t.PushWith(title, url, data)` to add fields to a crumb. Pass nil for `url` when you only have a title. The view sees custom fields alongside `title` and `url`, which always come from the crumb itself.

A `current: false` field excludes a crumb from `Current`. Other values, including zero and nil, leave it eligible. Bundled HTML views style items according to their position and whether they have a URL.

## Call a parent

Call the parent before adding the current page. Return errors so that generation stops when the parent is missing.

```go
func registerAbout(b *breadcrumbs.Breadcrumbs) error {
	return b.For("about", func(t *breadcrumbs.Trail, _ ...any) error {
		if err := t.Parent("home"); err != nil {
			return err
		}
		t.Push("About")
		return nil
	})
}
```

The same definition can recurse with distinct parameters, as when each category passes its parent category. Repeating an active definition with equal arguments returns `ErrCycle`. Longer chains return `ErrDepth` when they exceed 64 parents.

## Read the parameters

Named calls pass their variadic arguments as Go values, so a callback can accept a struct, map, or scalar through a type assertion. Check the slice length and type before accessing an argument supplied by external input. Route-bound calls supply strings and nils in route order. To load related records, use the context returned by `t.Context()`.

## Hooks and generators

`Before` and `After` append callbacks in registration order. Each call to `Generate` takes a snapshot of definitions and hooks and calls them outside the registry lock. Hooks run around the whole trail. A closure that shares application state across calls needs its own synchronization.

`SetGenerator` accepts a typed function. To extend the default behavior, call `GenerateTrail(ctx, defs, name, params...)` from your function and work with the result. Pass nil to restore the default generator.

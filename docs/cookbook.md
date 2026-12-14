# Cookbook

Use these patterns to share trail definitions across pages, layouts, and packages.

## Category and item pages

Register `home`, `categories.show`, and `items.show`. In an item's callback, call `t.Parent("categories.show", item.Category)` before pushing the item's title. Have the category callback call `t.Parent("home")` first. Use a named call with the loaded item when your definition accepts a struct. Route-bound callbacks can instead load it from the route parameter.

## One layout for every page

Put `@breadcrumbs_render()` in the layout. Name each route and define its trail under the same name. During migration, set `MissingRouteBoundBreadcrumbException` to false if some routes intentionally lack trails.

## A 404 page with its own trail

Define `errors.404` and call its `home` parent. In your Laravel for Go error renderer, pass `crumbapp.WithRequest(r)` to `bladeapp.Render` and keep the response status at 404. The view can use `@breadcrumbs_render()`. See [route capture](route-bound.md#capture-the-route).

## Pagination

In an `After` hook, read the page from your application's request context. For pages after the first, add a crumb with the page number. Pass `map[string]any{"current": false}` to `PushWith` if `Current` should continue to return the underlying page.

## Definitions from a second package

Pass the same manager to both packages during application setup. The second package calls `For` on it. Use distinct names for independent features and propagate `ErrDuplicate` if names collide.

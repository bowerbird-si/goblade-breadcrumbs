# Breadcrumbs threat model

The package calls registered Go code to assemble a trail, then passes that trail to GoBlade. The application controls the callbacks, the loader and the templates.

| Input | Trust boundary |
| --- | --- |
| Title, URL and custom values | May originate in a record, a request or another service |
| Route name and pattern | Registered by the application |
| Domain and path parameters | Supplied by the request and decoded by the router |
| Request URL | Built by Laravel for Go from request metadata |
| View names and template source | Selected and supplied by application code |

## Output handling

The seven bundled HTML views use escaped echoes in text and quoted attributes. HTML escaping preserves the structure of the view. Applications validate URL schemes and origins when link values can come from untrusted sources. Keep custom views under trusted loader roots and choose view names from fixed configuration or an allow-list.

The render directives return GoBlade's markup from a nested view. The engine shares its budgets and request data with that view. Nested renders can access application-level view bindings. Titles and URLs from the root trail remain plain strings.

The JSON-LD template uses GoBlade's PHP-style JSON encoder with `JSON_HEX_TAG` and `JSON_THROW_ON_ERROR`. Angle-bracket escapes prevent data from introducing script end or comment markup. Quotation marks and control characters are encoded as JSON. An encoding error fails the render.

## Request isolation and resource bounds

Capture stores route metadata and full URL in a fresh request scope. Overrides replace route selection within that scope while retaining the captured full URL. Mutation of the override is synchronized. The package does not serialize request data or store it on a shared manager.

The default generator holds a registry snapshot and runs callbacks outside the registry lock. It bounds parent depth, counts total definition invocations, and detects identical active calls. It limits accumulated crumbs, title and URL bytes, and top-level field count. GoBlade separately meters nested lookups, rendering, and emitted bytes. Applications that register custom generators and callbacks own their work, including any network requests or locks they add.

## Verification

Conformance covers escaping, request URL fallbacks, route parameters, and error behavior. Go tests cover route isolation, recursion and breadth limits, and exhaustion of nested view budgets. Fuzz targets exercise definition graphs, the seven HTML templates with arbitrary strings, and JSON-LD script escaping with arbitrary UTF-8 data.

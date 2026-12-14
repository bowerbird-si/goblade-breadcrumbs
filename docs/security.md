# Security

The manager executes application callbacks and passes their data to application or embedded Blade templates. Treat route parameters, titles, URLs, and custom data as untrusted input.

## Escaping

The seven bundled HTML views escape titles and URLs in text and quoted attributes. URL schemes remain the application's responsibility. Build relative links from trusted routes or check schemes and origins before using externally supplied links. GoBlade emits the rendered view as markup through the rendering directives. Keep view names fixed or choose them from an allow-list.

The JSON-LD view uses GoBlade's PHP-style JSON encoder with angle-bracket escaping. A title, URL, or image string cannot introduce a literal HTML closing tag or a comment into the script body. The encoder reports invalid JSON values as a render error.

## Bounds

The default generator limits depth to 64 parents, definition calls to 4,096, and accumulated crumbs to 1,024. It caps the total title and URL text at 1 MiB and accepts at most 4,096 top-level custom fields per trail. A repeated active definition with equal arguments returns `ErrCycle`. Blade applies its own depth, work, and output budgets, shared by views called from breadcrumb directives.

Callbacks and custom generators are application code. Bound their own I/O, recursion, and intermediate data. Treat nested parameter and data values as read-only when sharing them across requests.

## Request data

The route match, override and full URL live in the request's Go context. Use a fresh route scope for each request and pass only the values a job needs across asynchronous boundaries. See [the security policy](../SECURITY.md) for private reporting.

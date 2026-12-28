# goblade-breadcrumbs

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-breadcrumbs/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-breadcrumbs/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-breadcrumbs) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-breadcrumbs/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20207%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`diglactic/laravel-breadcrumbs`](https://github.com/diglactic/laravel-breadcrumbs): breadcrumb trails for Laravel for Go, with bundled templates rendered by goblade.

Community package, not affiliated with Laravel.

## Quick start

```sh
go get github.com/bowerbird-si/goblade-breadcrumbs
```

```go
package breadcrumbs_test

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/goblade-breadcrumbs"
)

func Example() {
	b := breadcrumbs.New()
	if err := b.For("home", func(t *breadcrumbs.Trail, _ ...any) error {
		t.PushLink("Home", "/")
		return nil
	}); err != nil {
		panic(err)
	}
	crumbs, err := b.Generate(context.Background(), "home")
	if err != nil {
		panic(err)
	}
	fmt.Println(crumbs[0].Title, *crumbs[0].URL)
	// Output: Home /
}
```

Use `b.Render(ctx, "home")` for Bootstrap 5 markup, or call `@breadcrumbs_render('home')` from Blade.

## PHP parity

<!-- kit:parity -->
Follows [diglactic/laravel-breadcrumbs](https://github.com/diglactic/laravel-breadcrumbs) 10.1.0 (commit `64245821155c`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 59 | 39 | 20 | 0 | 207 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/goblade-breadcrumbs/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- Use nonempty definition names. An empty name selects the current route. Route overrides need a request scope and are local to it.
- Macros are per-manager functions called with `CallMacro`. Register the functions from a PHP mixin individually.
- Register Go definitions and packages explicitly. Configure the manager in Go, customize generation with `SetGenerator`, and supply view overrides through the app's Blade loader. PHP class names, provider discovery, deferred PHP files, and publish commands have Go setup equivalents.
- Laravel for Go supplies raw path and domain parameters. Resolve models in your app and pass them explicitly. Fallback route diagnostics name the Go route pattern. Errors expose sentinels and structured details for Go callers.
- Custom fields use Go maps, which preserve literal string keys. Cycles and generation budgets stop unbounded trails. JSON-LD escapes angle brackets, orders Go map keys by name, and errors on unsupported JSON values. Outside requests, pass `WithFullURL` to override the localhost fallback.

See [Migrating from PHP](docs/migrating-from-php.md) for the call mapping and [parity.toml](parity.toml) for fixture references.

## Installation and configuration

Install `crumbapp.Package(b)` in Laravel for Go and use `@breadcrumbs_render()` to select the current route's trail. Standalone Go code can create a manager with `breadcrumbs.New()`. See [Getting started](docs/getting-started.md) and [Views](docs/views.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-breadcrumbs` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
15 tests · 207 PHP fixtures · 3 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`oxblade-breadcrumbs`](https://github.com/bowerbird-si/oxblade-breadcrumbs): the Rust version of this package.
- [`goblade`](https://github.com/bowerbird-si/goblade) ([docs](https://oss.bowerbird.si/goblade/)): the Blade engine that renders breadcrumb views.
- [`goblade-icons`](https://github.com/bowerbird-si/goblade-icons): icon components for GoBlade views.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [diglactic/laravel-breadcrumbs](https://github.com/diglactic/laravel-breadcrumbs). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

# Getting started

Use Go 1.27 or later. Rendering uses GoBlade, and the optional Laravel adapter supports Laravel for Go v0.4.0.

## Install

```sh
go get github.com/bowerbird-si/goblade-breadcrumbs
```

## Generate your first trail

```go
package main

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/goblade-breadcrumbs"
)

func main() {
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
}
```

This prints `Home /`. To render Bootstrap 5 markup instead, call `Render` and print the returned HTML string:

```go
html, err := b.Render(context.Background(), "home")
if err != nil {
	panic(err)
}
fmt.Print(html)
```

`For` returns `ErrDuplicate` on a second registration of the same name.

## Install in Laravel for Go

Import `github.com/bowerbird-si/goblade-breadcrumbs/laravel` as `crumbapp`. Pass `crumbapp.Package(b)` in your application's `framework.Options.Packages`. The adapter installs GoBlade with the breadcrumb namespace and adds route capture to the Web and API stacks. Use `crumbapp.From(r)` to get the manager in a handler.

In a Blade view, use `@breadcrumbs_render('home')` for the named trail or `@breadcrumbs_render()` for the current route. Read [Route-bound breadcrumbs](route-bound.md) to configure route names and optional parameters.

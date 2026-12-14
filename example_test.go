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

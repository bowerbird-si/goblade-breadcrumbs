package laravel_test

import (
	"fmt"
	"testing"

	"github.com/bowerbird-si/goblade-breadcrumbs"
)

const origin = "http://localhost"

func push(title, url string) breadcrumbs.Definition {
	return func(t *breadcrumbs.Trail, _ ...any) error {
		if url == "" {
			t.Push(title)
		} else {
			t.PushLink(title, url)
		}
		return nil
	}
}

func afterParent(parent string, def breadcrumbs.Definition) breadcrumbs.Definition {
	return func(t *breadcrumbs.Trail, params ...any) error {
		if err := t.Parent(parent); err != nil {
			return err
		}
		return def(t, params...)
	}
}

func paramText(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func record(prefix string, value any) breadcrumbs.Definition {
	data := value.(object)
	return push(data["title"].(string), prefix+paramText(data["id"]))
}

func registerDefinitions(test *testing.T, b *breadcrumbs.Breadcrumbs, set string) {
	test.Helper()
	forName := func(name string, def breadcrumbs.Definition) { must(test, b.For(name, def)) }
	home := push("Home", origin)
	before := func(t *breadcrumbs.Trail) error { t.Push("Before"); return nil }
	noop := func(*breadcrumbs.Trail, ...any) error { return nil }
	switch set {
	case "":
	case "basic":
		forName("home", home)
		forName("about", afterParent("home", push("About", origin+"/about")))
		forName("blog", afterParent("home", push("Blog", origin+"/blog")))
		forName("category", func(t *breadcrumbs.Trail, p ...any) error {
			return afterParent("blog", record(origin+"/blog/category/", p[0]))(t)
		})
		forName("post", func(t *breadcrumbs.Trail, p ...any) error {
			if err := t.Parent("category", p[0].(object)["category"]); err != nil {
				return err
			}
			return record(origin+"/blog/post/", p[0])(t)
		})
	case "list":
		forName("list", func(t *breadcrumbs.Trail, p ...any) error {
			for _, item := range p[0].([]object) {
				var link *string
				if url, exists := item["url"].(string); exists {
					link = &url
				}
				data, _ := item["data"].(object)
				t.PushWith(item["title"].(string), link, data)
			}
			return nil
		})
	case "noop":
		forName("noop", noop)
	case "home":
		forName("home", home)
	case "ancestors", "recursive":
		forName("blog", push("Blog", origin))
		forName("category", func(t *breadcrumbs.Trail, p ...any) error {
			category := p[0].(object)
			if parent := category["parent"]; parent != nil {
				if err := t.Parent("category", parent); err != nil {
					return err
				}
			} else if err := t.Parent("blog"); err != nil {
				return err
			}
			ancestors, _ := category["ancestors"].([]any)
			for _, ancestor := range ancestors {
				if err := record(origin+"/category/", ancestor)(t); err != nil {
					return err
				}
			}
			return record(origin+"/category/", category)(t)
		})
	case "chain":
		forName("home", func(t *breadcrumbs.Trail, _ ...any) error { t.Push("Some Data").Push("Another Set"); return nil })
		forName("blog.index", afterParent("home", push("Yet Another", "")))
	case "two":
		for name, format := range map[string]string{
			"sample": "Sample %s, %s", "items": "Items %s, %s", "opt": "Opt %s, %s", "domain": "Account %s, page %s",
		} {
			forName(name, func(t *breadcrumbs.Trail, p ...any) error {
				t.Push(fmt.Sprintf(format, paramText(p[0]), paramText(p[1])))
				return nil
			})
		}
	case "current-flag":
		forName("home", home)
		forName("post", func(t *breadcrumbs.Trail, p ...any) error {
			if err := afterParent("home", record(origin+"/blog/post/", p[0]))(t); err != nil {
				return err
			}
			t.PushWith("Page 2", nil, object{"current": false})
			return nil
		})
	case "flags":
		forName("flags", func(t *breadcrumbs.Trail, p ...any) error {
			t.PushLink("Home", origin).PushWith("Last", nil, object{"current": p[0]})
			return nil
		})
	case "page":
		forName("home", home)
		forName("page", func(t *breadcrumbs.Trail, p ...any) error {
			id := paramText(p[0])
			return afterParent("home", push("Page "+id, origin+"/page/"+id))(t)
		})
	case "bound":
		forName("home", home)
		forName("bound", func(t *breadcrumbs.Trail, p ...any) error {
			// Bind explicitly in Go code. The adapter supplies the path value.
			id := p[0].(string)
			post := object{"id": id, "title": "Post " + id}
			return afterParent("home", record("/post/", post))(t)
		})
	case "hooks":
		must(test, b.Before(before))
		forName("home", home)
		must(test, b.After(func(t *breadcrumbs.Trail) error {
			if page, _ := t.Context().Value(pageKey{}).(int); page > 1 {
				t.Push(fmt.Sprintf("Page %d", page))
			}
			return nil
		}))
	case "empty-root":
		must(test, b.Before(before))
		forName("home", noop)
		must(test, b.After(func(t *breadcrumbs.Trail) error { t.Push("After"); return nil }))
	case "missing-parent":
		forName("child", afterParent("nope", push("Child", "")))
	case "deep":
		for i := 0; i <= 40; i++ {
			def := push(fmt.Sprintf("Level %d", i), "")
			if i > 0 {
				def = afterParent(fmt.Sprintf("level%d", i-1), def)
			}
			forName(fmt.Sprintf("level%d", i), def)
		}
	case "errors-404":
		forName("home", home)
		forName("errors.404", afterParent("home", push("Not Found", "")))
	case "contact":
		forName("contact", push("Contact", "/contact"))
	case "shared":
		forName("first", push("First", "/first"))
		forName("second", push("Second", "/second"))
	case "override-suffix":
		forName("pages::home", push("Home", "/"))
	default:
		test.Fatalf("unknown definitions %q", set)
	}
}

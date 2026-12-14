package breadcrumbs_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-breadcrumbs"
)

func check(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func registerTitle(t testing.TB, b *breadcrumbs.Breadcrumbs, name string) {
	t.Helper()
	check(t, b.For(name, func(trail *breadcrumbs.Trail, _ ...any) error {
		trail.Push(name)
		return nil
	}))
}

func TestTrailLimits(t *testing.T) {
	tests := []struct {
		name string
		want error
		def  breadcrumbs.Definition
	}{
		{"cycle", breadcrumbs.ErrCycle, func(trail *breadcrumbs.Trail, p ...any) error {
			return trail.Parent("root", p...)
		}},
		{"depth", breadcrumbs.ErrDepth, func(trail *breadcrumbs.Trail, p ...any) error {
			return trail.Parent("root", p[0].(int)+1)
		}},
		{"crumbs", breadcrumbs.ErrBudget, func(trail *breadcrumbs.Trail, _ ...any) error {
			for range breadcrumbs.MaxCrumbs + 1 {
				trail.Push("crumb")
			}
			return nil
		}},
		{"text", breadcrumbs.ErrBudget, func(trail *breadcrumbs.Trail, _ ...any) error {
			trail.PushLink("one", strings.Repeat("x", breadcrumbs.MaxTrailTextBytes))
			return nil
		}},
		{"fields", breadcrumbs.ErrBudget, func(trail *breadcrumbs.Trail, _ ...any) error {
			crumbData := make(map[string]any)
			for i := range breadcrumbs.MaxTrailFields + 1 {
				crumbData[fmt.Sprint(i)] = nil
			}
			trail.PushWith("one", nil, crumbData)
			return nil
		}},
		{"calls", breadcrumbs.ErrBudget, func(trail *breadcrumbs.Trail, _ ...any) error {
			for range breadcrumbs.MaxTrailCalls {
				if err := trail.Parent("noop"); err != nil {
					return err
				}
			}
			return nil
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b := breadcrumbs.New()
			check(t, b.For("root", test.def))
			check(t, b.For("noop", func(*breadcrumbs.Trail, ...any) error { return nil }))
			crumbs, err := b.Generate(t.Context(), "root", 0)
			if !errors.Is(err, test.want) || crumbs != nil {
				t.Fatalf("got %v, %v; want %v", crumbs, err, test.want)
			}
		})
	}
}

func TestRegistrySnapshotAndHooks(t *testing.T) {
	b := breadcrumbs.New()
	var once sync.Once
	check(t, b.Before(func(trail *breadcrumbs.Trail) error {
		once.Do(func() { registerTitle(t, b, "parent") })
		trail.Push("before")
		return nil
	}))
	check(t, b.For("root", func(trail *breadcrumbs.Trail, _ ...any) error {
		// Generation still reports an invalid parent if the callback ignores it.
		_ = trail.Parent("parent")
		trail.Push("root")
		return nil
	}))
	check(t, b.After(func(trail *breadcrumbs.Trail) error { trail.Push("after"); return nil }))
	if _, err := b.Generate(t.Context(), "root"); !errors.Is(err, breadcrumbs.ErrInvalid) {
		t.Fatal(err)
	}
	got, err := b.Generate(t.Context(), "root")
	check(t, err)
	if len(got) != 4 || got[0].Title != "before" || got[1].Title != "parent" || got[2].Title != "root" || got[3].Title != "after" {
		t.Fatalf("unexpected trail %+v", got)
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := b.Generate(cancelled, "root"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestConcurrentRouteScopes(t *testing.T) {
	b := breadcrumbs.New()
	registerTitle(t, b, "fallback")
	check(t, b.For("page", func(trail *breadcrumbs.Trail, params ...any) error {
		trail.Push(params[0].(string))
		return nil
	}))
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			page := fmt.Sprint(i)
			ctx := breadcrumbs.WithRoute(t.Context(), breadcrumbs.Route{Name: "fallback", URI: "/"})
			if err := b.SetCurrentRoute(ctx, "page", page); err != nil {
				t.Error(err)
				return
			}
			crumb, err := b.Current(ctx)
			if err != nil || crumb == nil || crumb.Title != page {
				t.Errorf("request %s received %+v, %v", page, crumb, err)
			}
			if err := b.ClearCurrentRoute(ctx); err != nil {
				t.Error(err)
				return
			}
			crumb, err = b.Current(ctx)
			if err != nil || crumb == nil || crumb.Title != "fallback" {
				t.Errorf("clear request %s received %+v, %v", page, crumb, err)
			}
		})
	}
	for i := range 32 {
		wg.Go(func() {
			if err := b.For(fmt.Sprintf("added%d", i), func(*breadcrumbs.Trail, ...any) error { return nil }); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if err := b.SetCurrentRoute(t.Context(), "page", "outside"); !errors.Is(err, breadcrumbs.ErrRouteScope) {
		t.Fatal(err)
	}
	if err := b.ClearCurrentRoute(t.Context()); !errors.Is(err, breadcrumbs.ErrRouteScope) {
		t.Fatal(err)
	}
}

func TestMacros(t *testing.T) {
	b := breadcrumbs.New()
	other := breadcrumbs.New()
	macro := func(ctx context.Context, manager *breadcrumbs.Breadcrumbs, params ...any) (any, error) {
		return manager.Generate(ctx, params[0].(string))
	}
	registerTitle(t, b, "home")
	check(t, b.Macro("trail", macro))
	if !b.HasMacro("trail") || other.HasMacro("trail") {
		t.Fatal("macro leaked across managers")
	}
	out, err := b.CallMacro(t.Context(), "trail", "home")
	check(t, err)
	if crumbs := out.([]breadcrumbs.Crumb); len(crumbs) != 1 || crumbs[0].Title != "home" {
		t.Fatal(crumbs)
	}
	b.FlushMacros()
	if _, err := b.CallMacro(t.Context(), "trail"); !errors.Is(err, breadcrumbs.ErrMacro) {
		t.Fatal(err)
	}
}

func TestBladeHelpersAndLimits(t *testing.T) {
	loader := goblade.ChainLoader([]goblade.Loader{goblade.MemoryLoader(map[string]string{
		"recursive": "@breadcrumbs_render('home')",
		"partial":   "<b>{{ breadcrumbs[0].title }}</b>",
	})}, map[string]goblade.Loader{"breadcrumbs": breadcrumbs.Views()})
	b := breadcrumbs.New(goblade.WithLoader(loader))
	registerTitle(t, b, "home")
	engine := goblade.New(append([]goblade.Option{goblade.WithLoader(loader)}, b.BladeOptions()...)...)
	ctx := breadcrumbs.WithRoute(t.Context(), breadcrumbs.Route{Name: "home", URI: "/"})
	out, err := engine.RenderString(`@if(breadcrumbs_exists()){{ breadcrumbs_current().title }}@endif()@breadcrumbs_view('partial', 'home')`, nil, goblade.WithContext(ctx))
	check(t, err)
	if out != "home<b>home</b>" {
		t.Fatalf("got %q", out)
	}
	_, err = engine.RenderString("@breadcrumbs_render('missing')", nil)
	if !errors.Is(err, breadcrumbs.ErrInvalid) {
		t.Fatalf("missing sentinel: %v", err)
	}
	_, err = engine.RenderString("@breadcrumbs_view(42)", nil)
	if !errors.Is(err, breadcrumbs.ErrArgument) {
		t.Fatalf("missing sentinel: %v", err)
	}
	config := b.Config()
	config.View = "recursive"
	b.SetConfig(config)
	_, err = engine.Render("recursive", nil)
	if !errors.Is(err, goblade.ErrLimit) {
		t.Fatalf("nested render: %v", err)
	}
	tight := goblade.New(append([]goblade.Option{goblade.WithLoader(loader), goblade.MaxOutputBytes(8)}, b.BladeOptions()...)...)
	_, err = tight.RenderString("@breadcrumbs_view('partial','home')", nil)
	if !errors.Is(err, goblade.ErrLimit) {
		t.Fatalf("output budget: %v", err)
	}
}

func TestCrumbDataCopy(t *testing.T) {
	url := "/real"
	data := map[string]any{"title": "fake", "url": "fake", "icon": "house", "7": "literal key"}
	trail := breadcrumbs.NewTrail(t.Context())
	trail.PushWith("Real", &url, data)
	url = "/changed"
	delete(data, "icon")
	got, err := trail.Result()
	check(t, err)
	fields := got[0].Fields()
	if fields["url"] != "/real" || fields["title"] != "Real" || fields["icon"] != "house" || fields["7"] != "literal key" {
		t.Fatalf("unexpected fields %#v", fields)
	}
}

func TestRuntimeConfigAndGenerator(t *testing.T) {
	b := breadcrumbs.New()
	registerTitle(t, b, "home")
	b.SetGenerator(func(ctx context.Context, defs breadcrumbs.Definitions, name string, p ...any) ([]breadcrumbs.Crumb, error) {
		crumbs, err := breadcrumbs.GenerateTrail(ctx, defs, name, p...)
		return append(crumbs, breadcrumbs.Crumb{Title: "extra"}), err
	})
	crumbs, err := b.Generate(t.Context(), "home")
	check(t, err)
	if len(crumbs) != 2 || crumbs[0].Title != "home" || crumbs[1].Title != "extra" {
		t.Fatal(crumbs)
	}
	cfg := b.Config()
	cfg.View = "breadcrumbs::uikit"
	b.SetConfig(cfg)
	out, err := b.Render(t.Context(), "home")
	check(t, err)
	if !strings.HasPrefix(out, `<ul class="uk-breadcrumb">`) {
		t.Fatal(out)
	}
	b.SetGenerator(nil)
	crumbs, err = b.Generate(t.Context(), "home")
	check(t, err)
	if len(crumbs) != 1 {
		t.Fatal(crumbs)
	}
}

func TestEmptyNameReserved(t *testing.T) {
	b := breadcrumbs.New()
	err := b.For("", func(*breadcrumbs.Trail, ...any) error { return nil })
	if !errors.Is(err, breadcrumbs.ErrArgument) {
		t.Fatal(err)
	}
}

func TestGateRegressions(t *testing.T) {
	t.Run("distinct-pointers-not-cycle", func(t *testing.T) {
		parent, child := new(1), new(1)
		b := breadcrumbs.New()
		check(t, b.For("node", func(tr *breadcrumbs.Trail, params ...any) error {
			p := params[0].(*int)
			if p == child {
				if err := tr.Parent("node", parent); err != nil {
					return err
				}
				tr.Push("Child")
				return nil
			}
			tr.Push("Parent")
			return nil
		}))
		crumbs, err := b.Generate(t.Context(), "node", child)
		check(t, err)
		if len(crumbs) != 2 || crumbs[0].Title != "Parent" || crumbs[1].Title != "Child" {
			t.Fatalf("got %+v", crumbs)
		}
	})

	t.Run("distinct-closures-not-cycle", func(t *testing.T) {
		makeFn := func(n int) func() int { return func() int { return n } }
		b := breadcrumbs.New()
		check(t, b.For("step", func(tr *breadcrumbs.Trail, params ...any) error {
			n := params[0].(func() int)()
			if n > 0 {
				if err := tr.Parent("step", makeFn(n-1)); err != nil {
					return err
				}
			}
			tr.Push(fmt.Sprintf("Step %d", n))
			return nil
		}))
		crumbs, err := b.Generate(t.Context(), "step", makeFn(2))
		check(t, err)
		if len(crumbs) != 3 || crumbs[0].Title != "Step 0" || crumbs[2].Title != "Step 2" {
			t.Fatalf("got %+v", crumbs)
		}
	})

	t.Run("struct-with-slice-in-any-no-panic", func(t *testing.T) {
		type box struct{ V any }
		b := breadcrumbs.New()
		check(t, b.For("box", func(tr *breadcrumbs.Trail, params ...any) error {
			return tr.Parent("box", params[0])
		}))
		_, err := b.Generate(t.Context(), "box", box{V: []int{1, 2}})
		if !errors.Is(err, breadcrumbs.ErrCycle) {
			t.Fatalf("got %v, want ErrCycle", err)
		}
	})

	t.Run("empty-vs-nil-slice-single-call", func(t *testing.T) {
		calls := 0
		b := breadcrumbs.New()
		check(t, b.For("x", func(tr *breadcrumbs.Trail, _ ...any) error {
			calls++
			return tr.Parent("x")
		}))
		_, err := b.Generate(t.Context(), "x", []any{}...)
		if !errors.Is(err, breadcrumbs.ErrCycle) || calls != 1 {
			t.Fatalf("got err=%v calls=%d; want ErrCycle and 1 call", err, calls)
		}
	})

	t.Run("typed-nil-error-no-panic", func(t *testing.T) {
		b := breadcrumbs.New()
		check(t, b.For("nilerr", func(*breadcrumbs.Trail, ...any) error {
			var err *breadcrumbs.Error
			return err
		}))
		_, err := b.Generate(t.Context(), "nilerr")
		if err == nil {
			t.Fatal("expected typed-nil error to be returned")
		}
	})

	t.Run("explicit-zero-view-in-blade", func(t *testing.T) {
		loader := goblade.MemoryLoader(map[string]string{
			"0":    "zero:@foreach(c in breadcrumbs){{ c.title }}@endforeach()",
			"page": "@breadcrumbs_view('0', 'home')",
		})
		b := breadcrumbs.New(goblade.WithLoader(loader))
		registerTitle(t, b, "home")
		direct, err := b.View(t.Context(), "0", "home")
		check(t, err)
		engine := goblade.New(append([]goblade.Option{goblade.WithLoader(loader)}, b.BladeOptions()...)...)
		viaBlade, err := engine.Render("page", nil, goblade.WithContext(t.Context()))
		check(t, err)
		if direct != "zero:home" || viaBlade != "zero:home" {
			t.Fatalf("direct=%q viaBlade=%q", direct, viaBlade)
		}
	})

	t.Run("quoted-name-error-messages", func(t *testing.T) {
		b := breadcrumbs.New()
		_, err := b.Generate(t.Context(), `x"y`)
		if err == nil || err.Error() != `Breadcrumb not found with name "x"y"` {
			t.Fatalf("invalid message: %v", err)
		}
		registerTitle(t, b, `x"y`)
		dup := b.For(`x"y`, func(*breadcrumbs.Trail, ...any) error { return nil })
		if dup == nil || dup.Error() != `Breadcrumb name "x"y" has already been registered` {
			t.Fatalf("duplicate message: %v", dup)
		}
	})
}

package breadcrumbs

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/bowerbird-si/goblade"
)

//go:embed views/*.blade.html
var viewFS embed.FS

// Views returns the loader for PHP's eight bundled views. Mount it under the
// "breadcrumbs" namespace with goblade.ChainLoader or Laravel's Blade adapter.
func Views() goblade.Loader {
	root, _ := fs.Sub(viewFS, "views")
	return goblade.FSLoader(root)
}

// Renderer renders a named Blade view using the calling context and data.
type Renderer func(context.Context, string, map[string]any) (string, error)

type rendererKey struct{}

// WithRenderer selects an application renderer for View and Render, for
// example one that resolves overrides in the application's Blade filesystem.
func WithRenderer(ctx context.Context, renderer Renderer) context.Context {
	return context.WithValue(ctx, rendererKey{}, renderer)
}

// View generates a trail and renders the selected view, as PHP's
// Breadcrumbs::view does. The view receives the flattened breadcrumbs list.
func (b *Breadcrumbs) View(ctx context.Context, view, name string, params ...any) (string, error) {
	data, err := b.viewData(ctx, b.Config(), name, params)
	if err != nil {
		return "", err
	}
	return b.renderView(ctx, view, data)
}

// Render uses the configured view, as PHP's Breadcrumbs::render does.
func (b *Breadcrumbs) Render(ctx context.Context, name string, params ...any) (string, error) {
	config := b.Config()
	if config.View == "" || config.View == "0" {
		return "", &Error{Kind: ErrViewNotSet}
	}
	data, err := b.viewData(ctx, config, name, params)
	if err != nil {
		return "", err
	}
	return b.renderView(ctx, config.View, data)
}

func (b *Breadcrumbs) renderView(ctx context.Context, view string, data map[string]any) (string, error) {
	if render, _ := ctx.Value(rendererKey{}).(Renderer); render != nil {
		return render(ctx, view, data)
	}
	return b.engine.Render(view, data, goblade.WithContext(ctx))
}

func (b *Breadcrumbs) viewData(ctx context.Context, config Config, name string, params []any) (map[string]any, error) {
	crumbs, err := b.generate(ctx, config, name, params)
	if err != nil {
		return nil, err
	}
	return map[string]any{"breadcrumbs": fieldsOf(crumbs)}, nil
}

func fieldsOf(crumbs []Crumb) []map[string]any {
	fields := make([]map[string]any, len(crumbs))
	for i, crumb := range crumbs {
		fields[i] = crumb.Fields()
	}
	return fields
}

// BladeOptions installs PHP's template facade equivalents. Use
// @breadcrumbs_render('home'), @breadcrumbs_view('breadcrumbs::tailwind', 'home')
// or the breadcrumbs_generate, breadcrumbs_exists and breadcrumbs_current
// expression functions. Omit the name to resolve the current route.
func (b *Breadcrumbs) BladeOptions() []goblade.Option {
	return []goblade.Option{
		goblade.WithDirectiveFunc("breadcrumbs_render", func(d *goblade.DirectiveContext) (goblade.HTML, error) {
			return b.directive(d, false)
		}),
		goblade.WithDirectiveFunc("breadcrumbs_view", func(d *goblade.DirectiveContext) (goblade.HTML, error) {
			return b.directive(d, true)
		}),
		goblade.WithShare("breadcrumbs_generate", func(ctx context.Context, args ...any) ([]map[string]any, error) {
			name, params, err := splitArgs(args)
			if err != nil {
				return nil, err
			}
			crumbs, err := b.Generate(ctx, name, params...)
			if err != nil {
				return nil, err
			}
			return fieldsOf(crumbs), nil
		}),
		goblade.WithShare("breadcrumbs_exists", func(ctx context.Context, args ...any) (bool, error) {
			name, params, err := splitArgs(args)
			if err == nil && len(params) != 0 {
				err = fmt.Errorf("%w: breadcrumbs_exists takes only a name", ErrArgument)
			}
			return err == nil && b.Exists(ctx, name), err
		}),
		goblade.WithShare("breadcrumbs_current", func(ctx context.Context) (map[string]any, error) {
			crumb, err := b.Current(ctx)
			if crumb == nil || err != nil {
				return nil, err
			}
			return crumb.Fields(), nil
		}),
		goblade.WithShare("breadcrumbs_full_url", fullURL),
	}
}

func splitArgs(args []any) (name string, params []any, err error) {
	if len(args) == 0 {
		return "", nil, nil
	}
	if args[0] == nil {
		return "", args[1:], nil
	}
	name, ok := args[0].(string)
	if !ok {
		return "", nil, fmt.Errorf("%w: breadcrumb name must be a string or nil", ErrArgument)
	}
	return name, args[1:], nil
}

func (b *Breadcrumbs) directive(d *goblade.DirectiveContext, explicitView bool) (goblade.HTML, error) {
	config := b.Config()
	view := config.View
	args := d.Args
	if explicitView {
		if len(args) == 0 {
			return goblade.HTML{}, fmt.Errorf("%w: expected a view name", ErrArgument)
		}
		var ok bool
		view, ok = args[0].Value.(string)
		if !ok || view == "" {
			return goblade.HTML{}, fmt.Errorf("%w: expected a view name", ErrArgument)
		}
		args = args[1:]
	} else if view == "" || view == "0" {
		return goblade.HTML{}, &Error{Kind: ErrViewNotSet}
	}
	values := make([]any, len(args))
	for i, arg := range args {
		values[i] = arg.Value
	}
	name, params, err := splitArgs(values)
	if err != nil {
		return goblade.HTML{}, err
	}
	data, err := b.viewData(d.Context, config, name, params)
	if err != nil {
		return goblade.HTML{}, err
	}
	return d.RenderView(view, data)
}

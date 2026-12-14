package breadcrumbs

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"

	"github.com/bowerbird-si/goblade"
)

// Config holds the Go equivalents of the view and exception switches in
// config/breadcrumbs.php. Start with DefaultConfig to keep PHP's defaults.
type Config struct {
	View                                 string
	UnnamedRouteException                bool
	MissingRouteBoundBreadcrumbException bool
	InvalidNamedBreadcrumbException      bool
}

// DefaultConfig returns the view and exception defaults from PHP.
func DefaultConfig() Config {
	return Config{
		View:                                 "breadcrumbs::bootstrap5",
		UnnamedRouteException:                true,
		MissingRouteBoundBreadcrumbException: true,
		InvalidNamedBreadcrumbException:      true,
	}
}

// Definitions is the registry snapshot supplied to PHP's Generator::generate.
type Definitions struct {
	callbacks     map[string]Definition
	before, after []Hook
}

// Exists checks for a named definition in the snapshot.
func (d Definitions) Exists(name string) bool { return d.callbacks[name] != nil }

// Generator replaces the trail builder, like PHP's generator-class option.
type Generator func(context.Context, Definitions, string, ...any) ([]Crumb, error)

// GenerateTrail is PHP's Generator::generate: before hooks, the named
// definition and its parents, then after hooks.
func GenerateTrail(ctx context.Context, defs Definitions, name string, params ...any) ([]Crumb, error) {
	t := NewTrail(ctx)
	t.defs = defs
	for _, hook := range defs.before {
		if err := runHook(t, hook); err != nil {
			return nil, err
		}
	}
	if err := t.Parent(name, params...); err != nil {
		return nil, err
	}
	for _, hook := range defs.after {
		if err := runHook(t, hook); err != nil {
			return nil, err
		}
	}
	return t.Result()
}

func runHook(t *Trail, hook Hook) error {
	if err := t.ctx.Err(); err != nil {
		return err
	}
	err := hook(t)
	if t.err != nil {
		return t.err
	}
	return err
}

// MacroFunc is a PHP Macroable callback with an explicit manager and context.
type MacroFunc func(context.Context, *Breadcrumbs, ...any) (any, error)

// Breadcrumbs is PHP's Manager. Create one per application with New.
// Registrations and configuration changes are safe alongside generation.
// Registered callbacks can run concurrently and must synchronize shared state.
type Breadcrumbs struct {
	mu        sync.RWMutex
	defs      Definitions
	config    Config
	generator Generator
	macros    map[string]MacroFunc
	engine    *goblade.Engine
}

// New constructs a PHP Manager with the default generator and bundled views.
// Pass GoBlade options to configure the standalone renderer.
func New(opts ...goblade.Option) *Breadcrumbs {
	b := &Breadcrumbs{
		defs:      Definitions{callbacks: make(map[string]Definition)},
		config:    DefaultConfig(),
		generator: GenerateTrail,
		macros:    make(map[string]MacroFunc),
	}
	loader := goblade.ChainLoader(nil, map[string]goblade.Loader{"breadcrumbs": Views()})
	options := append([]goblade.Option{goblade.WithLoader(loader)}, opts...)
	b.engine = goblade.New(append(options, b.BladeOptions()...)...)
	return b
}

// Config returns a copy of PHP's breadcrumbs configuration.
func (b *Breadcrumbs) Config() Config {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.config
}

// SetConfig replaces PHP's breadcrumbs configuration for later calls.
func (b *Breadcrumbs) SetConfig(config Config) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.config = config
}

// SetGenerator replaces PHP's generator-class behavior. Pass nil to restore
// GenerateTrail. Custom generators can delegate to GenerateTrail with defs.
func (b *Breadcrumbs) SetGenerator(generator Generator) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if generator == nil {
		generator = GenerateTrail
	}
	b.generator = generator
}

// For registers PHP's Breadcrumbs::for definition. For example, register
// "home" with a callback that calls trail.PushLink("Home", "/").
func (b *Breadcrumbs) For(name string, def Definition) error {
	if def == nil || name == "" {
		return &Error{Kind: ErrArgument, Name: name}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.defs.Exists(name) {
		return &Error{Kind: ErrDuplicate, Name: name}
	}
	b.defs.callbacks[name] = def
	return nil
}

// Before appends a PHP before hook.
func (b *Breadcrumbs) Before(hook Hook) error { return b.addHook(true, hook) }

// After appends a PHP after hook.
func (b *Breadcrumbs) After(hook Hook) error { return b.addHook(false, hook) }

func (b *Breadcrumbs) addHook(before bool, hook Hook) error {
	if hook == nil {
		return &Error{Kind: ErrArgument}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if before {
		b.defs.before = append(b.defs.before, hook)
	} else {
		b.defs.after = append(b.defs.after, hook)
	}
	return nil
}

// Exists implements PHP's Breadcrumbs::exists. Use an empty name to look up
// the current route's breadcrumb, including errors.404 when unmatched.
func (b *Breadcrumbs) Exists(ctx context.Context, name string) bool {
	if name == "" {
		route, err := currentRoute(ctx)
		if err != nil {
			return false
		}
		name = route.Name
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.defs.Exists(name)
}

// Generate implements PHP's Breadcrumbs::generate. An empty name selects and
// uses the current route's parameters in place of params.
func (b *Breadcrumbs) Generate(ctx context.Context, name string, params ...any) ([]Crumb, error) {
	return b.generate(ctx, b.Config(), name, params)
}

func (b *Breadcrumbs) generate(ctx context.Context, config Config, name string, params []any) ([]Crumb, error) {
	bound := name == ""
	if bound {
		route, err := currentRoute(ctx)
		if err != nil {
			if !config.UnnamedRouteException {
				return []Crumb{}, nil
			}
			return nil, err
		}
		name, params = route.Name, route.Params
	}
	b.mu.RLock()
	defs := Definitions{maps.Clone(b.defs.callbacks), slices.Clone(b.defs.before), slices.Clone(b.defs.after)}
	generator := b.generator
	b.mu.RUnlock()
	crumbs, err := generator(ctx, defs, name, slices.Clone(params)...)
	var missing *Error
	if errors.As(err, &missing) && missing != nil && missing.Kind == ErrInvalid {
		if (bound && !config.MissingRouteBoundBreadcrumbException) || (!bound && !config.InvalidNamedBreadcrumbException) {
			return []Crumb{}, nil
		}
		return nil, &Error{Kind: ErrInvalid, Name: missing.Name, RouteBound: bound}
	}
	return crumbs, err
}

// Current returns the last crumb on the current route whose "current" data
// is not boolean false, as PHP's Breadcrumbs::current does.
func (b *Breadcrumbs) Current(ctx context.Context) (*Crumb, error) {
	crumbs, err := b.Generate(ctx, "")
	if err != nil {
		return nil, err
	}
	for i := len(crumbs) - 1; i >= 0; i-- {
		if flag, ok := crumbs[i].Data["current"].(bool); !ok || flag {
			return &crumbs[i], nil
		}
	}
	return nil, nil
}

// Macro registers or replaces one PHP Macroable callback on this manager.
func (b *Breadcrumbs) Macro(name string, macro MacroFunc) error {
	if name == "" || macro == nil {
		return &Error{Kind: ErrArgument, Name: name}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.macros[name] = macro
	return nil
}

// HasMacro reports whether PHP's Macroable would recognize the macro.
func (b *Breadcrumbs) HasMacro(name string) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.macros[name] != nil
}

// FlushMacros removes the manager's macros, as PHP's flushMacros does.
func (b *Breadcrumbs) FlushMacros() {
	b.mu.Lock()
	defer b.mu.Unlock()
	clear(b.macros)
}

// CallMacro invokes a callback registered through Macro.
func (b *Breadcrumbs) CallMacro(ctx context.Context, name string, params ...any) (any, error) {
	b.mu.RLock()
	macro := b.macros[name]
	b.mu.RUnlock()
	if macro == nil {
		return nil, &Error{Kind: ErrMacro, Name: name}
	}
	return macro(ctx, b, params...)
}

package breadcrumbs

import (
	"context"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
)

const (
	// MaxParentDepth is the maximum number of active parent calls below the root.
	MaxParentDepth = 64
	// MaxCrumbs is the maximum number of crumbs added by the default generator.
	MaxCrumbs = 1024
	// MaxTrailCalls is the maximum number of definition invocations in one trail.
	MaxTrailCalls = 4096
	// MaxTrailTextBytes caps the total title and URL bytes in a trail.
	MaxTrailTextBytes = 1 << 20
	// MaxTrailFields caps the total top-level custom data fields in a trail.
	MaxTrailFields = 4096
)

// Crumb is the object added by PHP's Generator::push, with nil for an absent
// URL. Data contains application-owned values, such as "current" or "image".
type Crumb struct {
	Title string
	URL   *string
	Data  map[string]any
}

// Fields returns the flattened object PHP exposes in Blade. Title and URL
// take precedence over keys with the same name in Data.
func (c Crumb) Fields() map[string]any {
	fields := make(map[string]any, len(c.Data)+2)
	maps.Copy(fields, c.Data)
	fields["title"], fields["url"] = c.Title, nil
	if c.URL != nil {
		fields["url"] = *c.URL
	}
	return fields
}

// MarshalJSON encodes the flattened object returned by PHP's Generator::push.
func (c Crumb) MarshalJSON() ([]byte, error) { return json.Marshal(c.Fields()) }

// Definition is PHP's Breadcrumbs::for callback. Params are passed in call or
// route order. Treat parameter values as read-only.
type Definition func(*Trail, ...any) error

// Hook is a PHP before or after callback.
type Hook func(*Trail) error

type frame struct {
	name   string
	params []any
}

// Trail is the request-local builder passed to PHP's Generator callbacks.
// It is used synchronously for the duration of a definition or hook.
type Trail struct {
	ctx       context.Context
	defs      Definitions
	stack     []frame
	crumbs    []Crumb
	calls     int
	textBytes int
	fields    int
	err       error
}

// NewTrail makes a builder with no registered parents, for example in a
// custom Generator or when testing a callback.
func NewTrail(ctx context.Context) *Trail {
	return &Trail{ctx: ctx, crumbs: []Crumb{}}
}

// Context returns the context of the call that started this trail.
func (t *Trail) Context() context.Context { return t.ctx }

// Push adds an unlinked crumb, as PHP's Generator::push($title) does.
func (t *Trail) Push(title string) *Trail { return t.PushWith(title, nil, nil) }

// PushLink adds a linked crumb, as PHP's Generator::push($title, $url) does.
func (t *Trail) PushLink(title, url string) *Trail { return t.PushWith(title, &url, nil) }

// PushWith adds a crumb and its data, like PHP's Generator::push. It copies
// the URL and the map itself. Treat nested values as read-only.
func (t *Trail) PushWith(title string, url *string, data map[string]any) *Trail {
	if t.err != nil {
		return t
	}
	remaining := MaxTrailTextBytes - t.textBytes
	if len(t.crumbs) >= MaxCrumbs || len(data) > MaxTrailFields-t.fields ||
		len(title) > remaining || (url != nil && len(*url) > remaining-len(title)) {
		t.err = &Error{Kind: ErrBudget}
		return t
	}
	t.fields += len(data)
	t.textBytes += len(title)
	if url != nil {
		t.textBytes += len(*url)
		url = new(*url)
	}
	fields := maps.Clone(data)
	delete(fields, "title")
	delete(fields, "url")
	t.crumbs = append(t.crumbs, Crumb{Title: title, URL: url, Data: fields})
	return t
}

// Parent runs another definition, like PHP's Generator::parent. If it fails,
// the first failure is retained, including when a callback ignores the error.
func (t *Trail) Parent(name string, params ...any) error {
	if t.err != nil {
		return t.err
	}
	if err := t.ctx.Err(); err != nil {
		t.err = err
		return err
	}
	for _, active := range t.stack {
		if active.name == name && paramsEqual(active.params, params) {
			t.err = &Error{Kind: ErrCycle, Name: name}
			return t.err
		}
	}
	if len(t.stack) > MaxParentDepth {
		t.err = &Error{Kind: ErrDepth, Name: name}
		return t.err
	}
	if t.calls >= MaxTrailCalls {
		t.err = &Error{Kind: ErrBudget, Name: name}
		return t.err
	}
	def := t.defs.callbacks[name]
	if def == nil {
		t.err = &Error{Kind: ErrInvalid, Name: name}
		return t.err
	}
	t.calls++
	t.stack = append(t.stack, frame{name, slices.Clone(params)})
	err := def(t, params...)
	t.stack = t.stack[:len(t.stack)-1]
	if t.err == nil {
		t.err = err
	}
	return t.err
}

// Result returns the trail built by PHP's Generator callbacks or its first
// error. It returns a copy of the slice.
func (t *Trail) Result() ([]Crumb, error) {
	if t.err != nil {
		return nil, t.err
	}
	if err := t.ctx.Err(); err != nil {
		return nil, err
	}
	return slices.Clone(t.crumbs), nil
}

func paramsEqual(a, b []any) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !paramEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func paramEqual(x, y any) bool {
	if x == nil || y == nil {
		return x == nil && y == nil
	}
	vx, vy := reflect.ValueOf(x), reflect.ValueOf(y)
	if vx.Type() != vy.Type() {
		return false
	}
	switch vx.Kind() {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan:
		return vx.Pointer() == vy.Pointer()
	case reflect.Func:
		if vx.IsNil() || vy.IsNil() {
			return vx.IsNil() && vy.IsNil()
		}
		return vx.Pointer() == vy.Pointer()
	}
	if vx.Type().Comparable() {
		return x == y
	}
	return reflect.DeepEqual(x, y)
}

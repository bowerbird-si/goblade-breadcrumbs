package breadcrumbs

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrDuplicate corresponds to PHP's DuplicateBreadcrumbException.
	ErrDuplicate = errors.New("breadcrumb already registered")
	// ErrInvalid corresponds to PHP's InvalidBreadcrumbException.
	ErrInvalid = errors.New("breadcrumb not found")
	// ErrUnnamedRoute corresponds to PHP's UnnamedRouteException.
	ErrUnnamedRoute = errors.New("current route is unnamed")
	// ErrViewNotSet corresponds to PHP's ViewNotSetException.
	ErrViewNotSet = errors.New("Breadcrumbs view not specified (check config/breadcrumbs.php)")
	// ErrCycle means a definition re-entered itself with the same parameters.
	ErrCycle = errors.New("breadcrumb parent cycle")
	// ErrDepth means a trail exceeded MaxParentDepth.
	ErrDepth = errors.New("breadcrumb parent depth exceeded")
	// ErrBudget means a trail exceeded its limit on crumbs, text bytes, fields or definition calls.
	ErrBudget = errors.New("breadcrumb generation budget exceeded")
	// ErrRouteScope means a route override needs a context initialized by WithRoute.
	ErrRouteScope = errors.New("breadcrumb route scope unavailable")
	// ErrMacro means a requested macro is unregistered.
	ErrMacro = errors.New("breadcrumb macro not found")
	// ErrArgument means an argument or callback is unusable.
	ErrArgument = errors.New("invalid breadcrumb argument")
)

// Error supplies the sentinel Kind and details about a failure. Like PHP's
// BaseException, use errors.As to inspect a breadcrumb error.
type Error struct {
	Kind       error
	Name       string
	Method     string
	URI        string
	RouteBound bool
}

// Error returns the breadcrumb error message.
func (e *Error) Error() string {
	switch e.Kind {
	case ErrDuplicate:
		return fmt.Sprintf(`Breadcrumb name "%s" has already been registered`, e.Name)
	case ErrInvalid:
		return fmt.Sprintf(`Breadcrumb not found with name "%s"`, e.Name)
	case ErrUnnamedRoute:
		return fmt.Sprintf("The current route (%s /%s) is not named", e.Method, strings.TrimPrefix(e.URI, "/"))
	}
	if e.Name != "" {
		return fmt.Sprintf("%s: %q", e.Kind, e.Name)
	}
	return e.Kind.Error()
}

// Unwrap exposes the sentinel for errors.Is.
func (e *Error) Unwrap() error { return e.Kind }

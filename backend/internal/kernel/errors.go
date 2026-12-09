package kernel

type Kind string

const (
	InvalidKind      Kind = "invalid"
	NotFoundKind     Kind = "not_found"
	ConflictKind     Kind = "conflict"
	ForbiddenKind    Kind = "forbidden"
	UnauthorizedKind Kind = "unauthorized"
)

type Error struct {
	Kind    Kind
	Message string
	Details map[string]any
}

func (e *Error) Error() string                   { return e.Message }
func Invalid(m string, d map[string]any) *Error  { return &Error{InvalidKind, m, d} }
func NotFound(m string) *Error                   { return &Error{NotFoundKind, m, nil} }
func Conflict(m string, d map[string]any) *Error { return &Error{ConflictKind, m, d} }
func Forbidden(m string) *Error                  { return &Error{ForbiddenKind, m, nil} }
func Unauthorized(m string) *Error               { return &Error{UnauthorizedKind, m, nil} }

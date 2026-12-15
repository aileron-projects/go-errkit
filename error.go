package errkit

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
)

// NewError returns a new instance of [Error].
// The detail is used as-is without formatting.
// Use [NewErrorf] to format the detail.
func NewError(cause error, message, detail string) *Error {
	return &Error{
		Cause:   cause,
		Message: message,
		Detail:  detail,
	}
}

// NewErrorf returns a new instance of [Error].
// The detail is formatted by [fmt.Sprintf] with the format and a.
// Use [NewError] when the detail does not need formatting.
func NewErrorf(cause error, message, format string, a ...any) *Error {
	return &Error{
		Cause:   cause,
		Message: message,
		Detail:  fmt.Sprintf(format, a...),
	}
}

// Error is a basic error type.
// Use [NewError] or [NewErrorf] to create an instance.
type Error struct {
	// Cause is the cause of this error, or the inner error.
	Cause error
	// Message is the error message.
	// Message is compared by [Error.Is].
	Message string
	// Detail is the error detail.
	// Detail is NOT compared by [Error.Is].
	Detail string
}

// Error implements the [error] interface.
// Error returns "<nil>" for a nil receiver.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	var b strings.Builder
	b.Grow(len(e.Message) + len(e.Detail) + 1)
	_, _ = b.WriteString(e.Message)
	if e.Detail != "" {
		_, _ = b.WriteString(" ")
		_, _ = b.WriteString(e.Detail)
	}
	if e.Cause != nil {
		_, _ = b.WriteString(" [")
		_, _ = b.WriteString(e.Cause.Error())
		_, _ = b.WriteString("]")
	}
	return b.String()
}

// Unwrap returns the inner error if any.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// Is reports whether this error matches the given error.
// Two errors match when their Message is equal.
// Is is called by [errors.Is].
// Is returns false when the receiver or the target is a nil *Error.
func (e *Error) Is(target error) bool {
	ee, ok := target.(*Error)
	if ok && e != nil && ee != nil {
		return e.Message == ee.Message
	}
	return false
}

// Map returns the error information as a map.
// Map returns nil for a nil receiver.
func (e *Error) Map() map[string]any {
	if e == nil {
		return nil
	}
	m := map[string]any{
		"message": e.Message,
		"detail":  e.Detail,
	}
	if cause := ToMap(e.Cause); cause != nil {
		m["cause"] = cause
	}
	return m
}

// SlogAttrs returns the error information as a slice of [slog.Attr].
// SlogAttrs returns nil for a nil receiver.
func (e *Error) SlogAttrs() []slog.Attr {
	if e == nil {
		return nil
	}
	a := []slog.Attr{
		slog.String("message", e.Message),
		slog.String("detail", e.Detail),
	}
	if causes := ToSlogAttrs(e.Cause); len(causes) > 0 {
		a = append(a, slog.GroupAttrs("cause", causes...))
	}
	return a
}

// SlogAttr returns the error information as a [slog.Attr].
// SlogAttr is shorthand for slog.GroupAttrs("error", e.SlogAttrs()...).
func (e *Error) SlogAttr() slog.Attr {
	return slog.GroupAttrs("error", e.SlogAttrs()...)
}

// MarshalJSON implements [json.Marshaler].
// Error is marshaled as {"message":"...","detail":"...","cause":{...}}.
func (e *Error) MarshalJSON() ([]byte, error) {
	if e == nil {
		return []byte("null"), nil
	}
	return json.Marshal(&struct {
		Message string `json:"message"`
		Detail  string `json:"detail,omitempty"`
		Cause   any    `json:"cause,omitempty"`
	}{
		Message: e.Message,
		Detail:  e.Detail,
		Cause:   jsonCause(e.Cause),
	})
}

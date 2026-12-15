package errkit

import (
	"encoding/json"
	"log/slog"
	"strconv"
)

// ToMap converts err into a map.
// If err implements `Map() map[string]any`, ToMap calls Map().
// ToMap returns nil when err is nil.
func ToMap(err error) map[string]any {
	if err == nil {
		return nil
	}
	if a, ok := err.(interface{ Map() map[string]any }); ok {
		return a.Map()
	}
	m := map[string]any{"message": err.Error()}
	if e := UnwrapErr(err); e != nil {
		m["causes"] = []map[string]any{ToMap(e)}
		return m
	}
	if errs := UnwrapErrs(err); len(errs) > 0 {
		s := make([]map[string]any, len(errs))
		for i, e := range errs {
			s[i] = ToMap(e)
		}
		m["causes"] = s
	}
	return m
}

// ToSlogAttrs converts err into a slice of [slog.Attr].
// If err implements `SlogAttrs() []slog.Attr`, ToSlogAttrs calls SlogAttrs().
// ToSlogAttrs returns nil when err is nil.
func ToSlogAttrs(err error) []slog.Attr {
	if err == nil {
		return nil
	}
	if a, ok := err.(interface{ SlogAttrs() []slog.Attr }); ok {
		return a.SlogAttrs()
	}
	s := []slog.Attr{slog.String("message", err.Error())}
	if e := UnwrapErr(err); e != nil {
		s = append(s, slog.GroupAttrs("cause", ToSlogAttrs(e)...))
		return s
	}
	if errs := UnwrapErrs(err); len(errs) > 0 {
		for i, e := range errs {
			s = append(s, slog.GroupAttrs("cause."+strconv.Itoa(i+1), ToSlogAttrs(e)...))
		}
	}
	return s
}

// ToSlogAttr converts err into a [slog.Attr].
// ToSlogAttr is shorthand for slog.GroupAttrs("error", ToSlogAttrs(err)...).
func ToSlogAttr(err error) slog.Attr {
	return slog.GroupAttrs("error", ToSlogAttrs(err)...)
}

// jsonCause returns a JSON-marshalable representation of the cause.
// Errors that implement [json.Marshaler] are returned as-is.
// Other errors are converted by [ToMap] because most errors
// have no exported fields and would be marshaled as "{}".
func jsonCause(err error) any {
	if err == nil {
		return nil
	}
	if m, ok := err.(json.Marshaler); ok {
		return m
	}
	return ToMap(err)
}

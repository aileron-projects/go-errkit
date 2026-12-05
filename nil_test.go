package errkit_test

import (
	"errors"
	"testing"

	"github.com/aileron-projects/go-errkit"
	"github.com/aileron-projects/go-tester"
)

// Typed nil pointers must not cause panics.

func TestErrInstance_TypedNil(t *testing.T) {
	t.Parallel()
	var nilIns *errkit.ErrInstance
	ins := &errkit.ErrInstance{Code: "c", Kind: "k"}
	t.Run("methods", func(t *testing.T) {
		tester.AssertEqual(t, "<nil>", nilIns.Error())
		tester.AssertEqual(t, nil, nilIns.Unwrap())
		tester.AssertEqual(t, false, nilIns.Is(ins))
		tester.AssertDeepEqual(t, nil, nilIns.Map())
		tester.AssertEqual(t, 0, len(nilIns.SlogAttrs()))
		tester.AssertEqual(t, "error", nilIns.SlogAttr().Key)
	})
	t.Run("errors.Is target", func(t *testing.T) {
		tester.AssertEqual(t, false, errors.Is(ins, nilIns))
	})
	t.Run("errors.Is err", func(t *testing.T) {
		tester.AssertEqual(t, false, errors.Is(nilIns, ins))
	})
	t.Run("cause", func(t *testing.T) {
		def := errkit.NewErrDefinition("c", "k", "m", nil, nil)
		err := def.New(nilIns)
		tester.AssertEqual(t, "c k :m [<nil>]", err.Error())
		tester.AssertDeepEqual(t, map[string]any{"code": "c", "kind": "k", "message": "m"}, err.Map())
		tester.AssertEqual(t, 3, len(err.SlogAttrs()))
	})
	t.Run("NewStack cause", func(t *testing.T) {
		def := errkit.NewErrDefinition("c", "k", "m", nil, nil)
		err := def.NewStack(nilIns)
		tester.AssertEqual(t, true, len(err.Frames) > 0)
	})
	t.Run("convert", func(t *testing.T) {
		tester.AssertDeepEqual(t, nil, errkit.ToMap(nilIns))
		tester.AssertEqual(t, 0, len(errkit.ToSlogAttrs(nilIns)))
	})
}

func TestError_TypedNil(t *testing.T) {
	t.Parallel()
	var nilErr *errkit.Error
	e := &errkit.Error{Message: "m"}
	t.Run("methods", func(t *testing.T) {
		tester.AssertEqual(t, "<nil>", nilErr.Error())
		tester.AssertEqual(t, nil, nilErr.Unwrap())
		tester.AssertEqual(t, false, nilErr.Is(e))
		tester.AssertDeepEqual(t, nil, nilErr.Map())
		tester.AssertEqual(t, 0, len(nilErr.SlogAttrs()))
		tester.AssertEqual(t, "error", nilErr.SlogAttr().Key)
	})
	t.Run("errors.Is target", func(t *testing.T) {
		tester.AssertEqual(t, false, errors.Is(e, nilErr))
	})
	t.Run("errors.Is err", func(t *testing.T) {
		tester.AssertEqual(t, false, errors.Is(nilErr, e))
	})
	t.Run("cause", func(t *testing.T) {
		err := errkit.NewError(nilErr, "m", "d")
		tester.AssertEqual(t, "m d [<nil>]", err.Error())
		tester.AssertDeepEqual(t, map[string]any{"message": "m", "detail": "d"}, err.Map())
		tester.AssertEqual(t, 2, len(err.SlogAttrs()))
	})
}

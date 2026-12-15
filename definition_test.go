package errkit_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"

	"github.com/aileron-projects/go-errkit"
	"github.com/aileron-projects/go-tester"
)

func TestErrDefinition_Instantiated(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		def    errkit.ErrDefinition
		target error
		same   bool
	}{
		"nil": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: nil,
			same:   false,
		},
		"not equal": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: io.EOF,
			same:   false,
		},
		"code mismatch": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: &errkit.ErrInstance{Code: "C", Kind: "k"},
			same:   false,
		},
		"kind mismatch": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: &errkit.ErrInstance{Code: "c", Kind: "K"},
			same:   false,
		},
		"message mismatch": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k", Message: "m"},
			target: &errkit.ErrInstance{Code: "c", Kind: "k", Message: "M"},
			same:   true,
		},
		"instance mismatch": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k", Instance: func() string { return "i" }},
			target: &errkit.ErrInstance{Code: "c", Kind: "k", Instance: "I"},
			same:   true,
		},
		"attrs mismatch": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k", Attrs: map[string]string{"foo": "bar"}},
			target: &errkit.ErrInstance{Code: "c", Kind: "k", Attrs: map[string]string{"FOO": "Bar"}},
			same:   true,
		},
		"same after unwrap": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: fmt.Errorf("outer error [%w]", &errkit.ErrInstance{Code: "c", Kind: "k"}),
			same:   true,
		},
		"wrapped by other instance": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: &errkit.ErrInstance{Code: "C", Kind: "K", Cause: &errkit.ErrInstance{Code: "c", Kind: "k"}},
			same:   true,
		},
		"not found in nested instances": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: &errkit.ErrInstance{Code: "C", Kind: "K", Cause: &errkit.ErrInstance{Code: "X", Kind: "k", Cause: io.EOF}},
			same:   false,
		},
		"joined": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: errors.Join(io.EOF, &errkit.ErrInstance{Code: "c", Kind: "k"}),
			same:   true,
		},
		"joined not found": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: errors.Join(io.EOF, &errkit.ErrInstance{Code: "C", Kind: "k"}),
			same:   false,
		},
		"wrapped joined": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: fmt.Errorf("outer [%w]", errors.Join(io.EOF, &errkit.ErrInstance{Code: "c", Kind: "k"})),
			same:   true,
		},
		"typed nil instance": {
			def:    errkit.ErrDefinition{Code: "c", Kind: "k"},
			target: (*errkit.ErrInstance)(nil),
			same:   false,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			is := tc.def.Instantiated(tc.target)
			tester.AssertEqual(t, tc.same, is)
		})
	}
}

func TestErrDefinition_New(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		instance *errkit.ErrInstance
		want     errkit.ErrInstance
	}{
		"zero value": {
			instance: (&errkit.ErrDefinition{}).New(nil),
			want:     errkit.ErrInstance{},
		},
		"non inner error": {
			instance: (&errkit.ErrDefinition{Code: "c", Kind: "k", Message: "m"}).New(nil),
			want:     errkit.ErrInstance{Code: "c", Kind: "k", Message: "m"},
		},
		"inner error": {
			instance: (&errkit.ErrDefinition{Code: "c", Kind: "k", Message: "m"}).New(io.EOF),
			want:     errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Cause: io.EOF},
		},
		"attrs": {
			instance: (&errkit.ErrDefinition{Code: "c", Kind: "k", Message: "m", Attrs: map[string]string{"foo": "bar"}}).New(nil),
			want:     errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Attrs: map[string]string{"foo": "bar"}},
		},
		"format message": {
			instance: (&errkit.ErrDefinition{Code: "c", Kind: "k", Message: "foo=%s"}).New(nil, "xxx"),
			want:     errkit.ErrInstance{Code: "c", Kind: "k", Message: "foo=xxx"},
		},
		"percent without values": {
			instance: (&errkit.ErrDefinition{Code: "c", Kind: "k", Message: "100% done"}).New(nil),
			want:     errkit.ErrInstance{Code: "c", Kind: "k", Message: "100% done"},
		},
		"percent with values": {
			instance: (&errkit.ErrDefinition{Code: "c", Kind: "k", Message: "%d%% done"}).New(nil, 100),
			want:     errkit.ErrInstance{Code: "c", Kind: "k", Message: "100% done"},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			tester.AssertEqual(t, tc.want.Code, tc.instance.Code)
			tester.AssertEqual(t, tc.want.Kind, tc.instance.Kind)
			tester.AssertEqual(t, tc.want.Instance, tc.instance.Instance)
			tester.AssertEqual(t, tc.want.Message, tc.instance.Message)
			tester.AssertDeepEqual(t, tc.want.Attrs, tc.instance.Attrs)
			tester.AssertEqual(t, 0, len(tc.instance.Frames))
			tester.AssertEqual(t, tc.want.Cause, tc.instance.Cause)
		})
	}
}

func TestErrDefinition_NewStack(t *testing.T) {
	t.Parallel()
	t.Run("zero value", func(t *testing.T) {
		var ed errkit.ErrDefinition
		e := ed.NewStack(nil)
		w := errkit.ErrInstance{}
		tester.AssertEqual(t, w.Code, e.Code)
		tester.AssertEqual(t, w.Kind, e.Kind)
		tester.AssertEqual(t, w.Message, e.Message)
		tester.AssertDeepEqual(t, w.Attrs, e.Attrs)
		tester.AssertEqual(t, true, len(e.Frames) > 0)
		tester.AssertEqual(t, nil, e.Cause)
	})
	t.Run("percent message", func(t *testing.T) {
		ed := &errkit.ErrDefinition{Message: "100% done"}
		tester.AssertEqual(t, "100% done", ed.NewStack(nil).Message)
		ed = &errkit.ErrDefinition{Message: "%d%% done"}
		tester.AssertEqual(t, "100% done", ed.NewStack(nil, 100).Message)
	})
	t.Run("cause without stack", func(t *testing.T) {
		e := (&errkit.ErrDefinition{Code: "c", Kind: "k", Message: "m", Attrs: map[string]string{"foo": "bar"}}).NewStack(io.EOF)
		w := errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Attrs: map[string]string{"foo": "bar"}}
		tester.AssertEqual(t, w.Code, e.Code)
		tester.AssertEqual(t, w.Kind, e.Kind)
		tester.AssertEqual(t, w.Message, e.Message)
		tester.AssertDeepEqual(t, w.Attrs, e.Attrs)
		tester.AssertEqual(t, true, len(e.Frames) > 0)
		tester.AssertEqual(t, io.EOF, e.Cause)
	})
	t.Run("inner error with stack", func(t *testing.T) {
		inner := &errkit.ErrInstance{Frames: []errkit.Frame{{}, {}}}
		e := (&errkit.ErrDefinition{Code: "c", Kind: "k", Message: "m", Attrs: map[string]string{"foo": "bar"}}).NewStack(inner)
		w := errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Attrs: map[string]string{"foo": "bar"}}
		tester.AssertEqual(t, w.Code, e.Code)
		tester.AssertEqual(t, w.Kind, e.Kind)
		tester.AssertEqual(t, w.Message, e.Message)
		tester.AssertDeepEqual(t, w.Attrs, e.Attrs)
		tester.AssertEqual(t, 0, len(e.Frames))
		tester.AssertEqual(t, error(inner), e.Cause)
	})
}

func TestErrInstance_Unwrap(t *testing.T) {
	t.Parallel()
	e := &errkit.ErrInstance{Cause: io.EOF}
	u := e.Unwrap()
	tester.AssertEqual(t, io.EOF, u)
}

func TestErrInstance_Error(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		err  *errkit.ErrInstance
		want string
	}{
		"code kind": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k"},
			want: "c k :",
		},
		"code kind instance": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Instance: "i"},
			want: "c k i :",
		},
		"code kind message": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m"},
			want: "c k :m",
		},
		"code kind instance message": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Instance: "i", Message: "m"},
			want: "c k i :m",
		},
		"attrs": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Attrs: map[string]string{"foo": "bar"}},
			want: "c k :m (foo=bar)",
		},
		"multiple attrs sorted": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Attrs: map[string]string{"d": "4", "b": "2", "a": "1", "c": "3"}},
			want: "c k :m (a=1,b=2,c=3,d=4)",
		},
		"cause": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Cause: io.EOF},
			want: "c k :m [EOF]",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := tc.err.Error()
			tester.AssertEqual(t, tc.want, got)
		})
	}
}

func TestErrInstance_Is(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		err    error
		target error
		same   bool
	}{
		"nil": {
			err:    nil,
			target: nil,
			same:   true,
		},
		"nil pointer err": {
			err:    (*errkit.ErrInstance)(nil),
			target: nil,
			same:   false,
		},
		"nil pointer target": {
			err:    nil,
			target: (*errkit.ErrInstance)(nil),
			same:   false,
		},
		"nil pointers": {
			err:    (*errkit.ErrInstance)(nil),
			target: (*errkit.ErrInstance)(nil),
			same:   true,
		},
		"nil target": {
			err:    &errkit.ErrInstance{Code: "c", Kind: "k"},
			target: nil,
			same:   false,
		},
		"equal": {
			err:    &errkit.ErrInstance{Code: "c", Kind: "k"},
			target: &errkit.ErrInstance{Code: "c", Kind: "k"},
			same:   true,
		},
		"not equal": {
			err:    &errkit.ErrInstance{Code: "c", Kind: "k"},
			target: io.EOF,
			same:   false,
		},
		"code mismatch": {
			err:    &errkit.ErrInstance{Code: "c", Kind: "k"},
			target: &errkit.ErrInstance{Code: "C", Kind: "k"},
			same:   false,
		},
		"kind mismatch": {
			err:    &errkit.ErrInstance{Code: "c", Kind: "k"},
			target: &errkit.ErrInstance{Code: "c", Kind: "K"},
			same:   false,
		},
		"instance mismatch": {
			err:    &errkit.ErrInstance{Code: "c", Kind: "k", Instance: "i"},
			target: &errkit.ErrInstance{Code: "c", Kind: "k", Instance: "I"},
			same:   true,
		},
		"message mismatch": {
			err:    &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m"},
			target: &errkit.ErrInstance{Code: "c", Kind: "k", Message: "M"},
			same:   true,
		},
		"attrs mismatch": {
			err:    &errkit.ErrInstance{Code: "c", Kind: "k", Attrs: map[string]string{"foo": "bar"}},
			target: &errkit.ErrInstance{Code: "c", Kind: "k", Attrs: map[string]string{"FOO": "Bar"}},
			same:   true,
		},
		"same after unwrap error": {
			err:    fmt.Errorf("outer error [%w]", &errkit.ErrInstance{Code: "c", Kind: "k"}),
			target: &errkit.ErrInstance{Code: "c", Kind: "k"},
			same:   true,
		},
		"same after unwrap errors": {
			err:    fmt.Errorf("outer error [%w] [%w]", io.EOF, &errkit.ErrInstance{Code: "c", Kind: "k"}),
			target: &errkit.ErrInstance{Code: "c", Kind: "k"},
			same:   true,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			tester.AssertEqual(t, tc.same, errors.Is(tc.err, tc.target))
		})
	}
}

func TestErrInstance_Map(t *testing.T) {
	t.Parallel()
	t.Run("minimum", func(t *testing.T) {
		e := &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m"}
		got := e.Map()
		want := map[string]any{
			"code":    "c",
			"kind":    "k",
			"message": "m",
		}
		tester.AssertDeepEqual(t, want, got)
	})
	t.Run("cause", func(t *testing.T) {
		e := &errkit.ErrInstance{Cause: io.EOF}
		got := e.Map()
		want := map[string]any{
			"message": "EOF",
		}
		tester.AssertDeepEqual(t, want, got["cause"].(map[string]any))
	})
	t.Run("attrs", func(t *testing.T) {
		e := &errkit.ErrInstance{Attrs: map[string]string{"foo": "bar"}}
		got := e.Map()
		want := map[string]string{
			"foo": "bar",
		}
		tester.AssertDeepEqual(t, want, got["attrs"].(map[string]string))
	})
	t.Run("instance", func(t *testing.T) {
		e := &errkit.ErrInstance{Instance: "ABC"}
		got := e.Map()
		want := map[string]any{
			"code":     "",
			"kind":     "",
			"message":  "",
			"instance": "ABC",
		}
		tester.AssertDeepEqual(t, want, got)
	})
	t.Run("frames", func(t *testing.T) {
		def := errkit.NewErrDefinition("c", "k", "m", nil, nil)
		e := def.NewStack(nil)
		got := e.Map()
		tester.AssertEqual(t, true, len(got["frames"].([]string)) > 0)
	})
	t.Run("frames format", func(t *testing.T) {
		e := &errkit.ErrInstance{Frames: []errkit.Frame{{Pkg: "p", File: "f.go", Func: "fn", Line: 1}}}
		tester.AssertDeepEqual(t, []string{"p:f.go:L1(fn)"}, e.Map()["frames"].([]string))
	})
}

func TestErrInstance_SlogAttrs(t *testing.T) {
	t.Parallel()
	t.Run("minimum", func(t *testing.T) {
		e := &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m"}
		got := e.SlogAttrs()
		want := []slog.Attr{
			slog.String("code", "c"),
			slog.String("kind", "k"),
			slog.String("message", "m"),
		}
		tester.AssertDeepEqual(t, want, got)
	})
	t.Run("cause", func(t *testing.T) {
		e := &errkit.ErrInstance{Cause: io.EOF}
		got := e.SlogAttrs()
		want := []slog.Attr{
			slog.String("code", ""),
			slog.String("kind", ""),
			slog.String("message", ""),
			slog.GroupAttrs("cause", slog.String("message", "EOF")),
		}
		tester.AssertDeepEqual(t, want, got)
	})
	t.Run("attrs", func(t *testing.T) {
		e := &errkit.ErrInstance{Attrs: map[string]string{"foo": "bar"}}
		got := e.SlogAttrs()
		want := []slog.Attr{
			slog.String("code", ""),
			slog.String("kind", ""),
			slog.String("message", ""),
			slog.GroupAttrs("attrs", slog.String("foo", "bar")),
		}
		tester.AssertDeepEqual(t, want, got)
	})
	t.Run("multiple attrs sorted", func(t *testing.T) {
		e := &errkit.ErrInstance{Attrs: map[string]string{"d": "4", "b": "2", "a": "1", "c": "3"}}
		want := []slog.Attr{
			slog.String("code", ""),
			slog.String("kind", ""),
			slog.String("message", ""),
			slog.GroupAttrs("attrs", slog.String("a", "1"), slog.String("b", "2"), slog.String("c", "3"), slog.String("d", "4")),
		}
		for range 100 { // Map iteration order is random, so check repeatedly.
			tester.AssertDeepEqual(t, want, e.SlogAttrs())
		}
	})
	t.Run("instance", func(t *testing.T) {
		e := &errkit.ErrInstance{Instance: "ABC"}
		got := e.SlogAttrs()
		want := []slog.Attr{
			slog.String("code", ""),
			slog.String("kind", ""),
			slog.String("message", ""),
			slog.String("instance", "ABC"),
		}
		tester.AssertDeepEqual(t, want, got)
	})
	t.Run("frames", func(t *testing.T) {
		def := errkit.NewErrDefinition("c", "k", "m", nil, nil)
		e := def.NewStack(nil)
		got := e.SlogAttrs()
		for _, a := range got {
			if a.Key == "frames" {
				tester.AssertEqual(t, true, len(a.Value.Any().([]string)) > 0)
				return
			}
		}
		t.Error("frame does not exist.")
	})
	t.Run("frames format", func(t *testing.T) {
		e := &errkit.ErrInstance{Frames: []errkit.Frame{{Pkg: "p", File: "f.go", Func: "fn", Line: 1}}}
		for _, a := range e.SlogAttrs() {
			if a.Key == "frames" {
				tester.AssertDeepEqual(t, []string{"p:f.go:L1(fn)"}, a.Value.Any().([]string))
				return
			}
		}
		t.Error("frame does not exist.")
	})
}

func TestErrInstance_MarshalJSON(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		err  *errkit.ErrInstance
		want string
	}{
		"nil": {
			err:  nil,
			want: `null`,
		},
		"minimum": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m"},
			want: `{"code":"c","kind":"k","message":"m"}`,
		},
		"all": {
			err: &errkit.ErrInstance{
				Code: "c", Kind: "k", Instance: "i", Message: "m",
				Attrs:  map[string]string{"b": "2", "a": "1"},
				Frames: []errkit.Frame{{Pkg: "p", File: "f.go", Func: "fn", Line: 1}},
				Cause:  io.EOF,
			},
			want: `{"cause":{"message":"EOF"},"code":"c","kind":"k","instance":"i","message":"m",` +
				`"attrs":{"a":"1","b":"2"},"frames":[{"pkg":"p","file":"f.go","func":"fn","line":1}]}`,
		},
		"wrapped cause": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Cause: fmt.Errorf("w [%w]", io.EOF)},
			want: `{"cause":{"causes":[{"message":"EOF"}],"message":"w [EOF]"},"code":"c","kind":"k","message":"m"}`,
		},
		"instance cause": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Cause: &errkit.ErrInstance{Code: "C", Kind: "K", Message: "M"}},
			want: `{"cause":{"code":"C","kind":"K","message":"M"},"code":"c","kind":"k","message":"m"}`,
		},
		"error cause": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Cause: &errkit.Error{Message: "M", Cause: io.EOF}},
			want: `{"cause":{"message":"M","cause":{"message":"EOF"}},"code":"c","kind":"k","message":"m"}`,
		},
		"typed nil cause": {
			err:  &errkit.ErrInstance{Code: "c", Kind: "k", Message: "m", Cause: (*errkit.ErrInstance)(nil)},
			want: `{"cause":null,"code":"c","kind":"k","message":"m"}`,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			b, err := json.Marshal(tc.err)
			tester.AssertEqual(t, nil, err)
			tester.AssertEqual(t, tc.want, string(b))
		})
	}
}

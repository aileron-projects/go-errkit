package errkit_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/aileron-projects/go-errkit"
)

func removeTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}

func ExampleError_SlogAttrs() {
	opts := &slog.HandlerOptions{
		ReplaceAttr: removeTime,
	}
	lgJSON := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	lgText := slog.New(slog.NewTextHandler(os.Stdout, opts))

	err := errkit.NewErrorf(io.EOF, "example", "foo=%s", "bar")

	lgJSON.InfoContext(context.Background(), "message.", "error", err.SlogAttrs())
	lgText.InfoContext(context.Background(), "message.", "error", err.SlogAttrs())
	// Output:
	// {"level":"INFO","msg":"message.","error":{"message":"example","detail":"foo=bar","cause":{"message":"EOF"}}}
	// level=INFO msg=message. error.message=example error.detail="foo=bar" error.cause.message=EOF
}

func ExampleError_SlogAttr() {
	opts := &slog.HandlerOptions{
		ReplaceAttr: removeTime,
	}
	lgJSON := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	lgText := slog.New(slog.NewTextHandler(os.Stdout, opts))

	err := errkit.NewErrorf(io.EOF, "example", "foo=%s", "bar")

	lgJSON.InfoContext(context.Background(), "message.", err.SlogAttr())
	lgText.InfoContext(context.Background(), "message.", err.SlogAttr())
	// Output:
	// {"level":"INFO","msg":"message.","error":{"message":"example","detail":"foo=bar","cause":{"message":"EOF"}}}
	// level=INFO msg=message. error.message=example error.detail="foo=bar" error.cause.message=EOF
}

func ExampleErrInstance_SlogAttrs() {
	opts := &slog.HandlerOptions{
		ReplaceAttr: removeTime,
	}
	lgJSON := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	lgText := slog.New(slog.NewTextHandler(os.Stdout, opts))

	def := errkit.NewErrDefinition("E123", "KindXXX", "example. foo=%s", map[string]string{"tag": "val"}, func() string { return "ABC" })
	err := def.New(io.EOF, "bar")

	lgJSON.InfoContext(context.Background(), "message.", "error", err.SlogAttrs())
	lgText.InfoContext(context.Background(), "message.", "error", err.SlogAttrs())
	// Output:
	// {"level":"INFO","msg":"message.","error":{"code":"E123","kind":"KindXXX","message":"example. foo=bar","attrs":{"tag":"val"},"instance":"ABC","cause":{"message":"EOF"}}}
	// level=INFO msg=message. error.code=E123 error.kind=KindXXX error.message="example. foo=bar" error.attrs.tag=val error.instance=ABC error.cause.message=EOF
}

func ExampleErrInstance_SlogAttr() {
	opts := &slog.HandlerOptions{
		ReplaceAttr: removeTime,
	}
	lgJSON := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	lgText := slog.New(slog.NewTextHandler(os.Stdout, opts))

	def := errkit.NewErrDefinition("E123", "KindXXX", "example. foo=%s", map[string]string{"tag": "val"}, func() string { return "ABC" })
	err := def.New(io.EOF, "bar")

	lgJSON.InfoContext(context.Background(), "message.", err.SlogAttr())
	lgText.InfoContext(context.Background(), "message.", err.SlogAttr())
	// Output:
	// {"level":"INFO","msg":"message.","error":{"code":"E123","kind":"KindXXX","message":"example. foo=bar","attrs":{"tag":"val"},"instance":"ABC","cause":{"message":"EOF"}}}
	// level=INFO msg=message. error.code=E123 error.kind=KindXXX error.message="example. foo=bar" error.attrs.tag=val error.instance=ABC error.cause.message=EOF
}

func ExampleToMap() {
	e1 := errors.New("example1")
	e2 := errors.New("example2")

	fmt.Println(errkit.ToMap(e1))
	fmt.Println(errkit.ToMap(fmt.Errorf("example3 [%w]", e1)))
	fmt.Println(errkit.ToMap(errors.Join(e1, e2)))
	// Output:
	// map[message:example1]
	// map[causes:[map[message:example1]] message:example3 [example1]]
	// map[causes:[map[message:example1] map[message:example2]] message:example1
	// example2]
}

func ExampleToSlogAttrs() {
	e1 := errors.New("example1")
	e2 := errors.New("example2")

	fmt.Println(errkit.ToSlogAttrs(e1))
	fmt.Println(errkit.ToSlogAttrs(fmt.Errorf("example3 [%w]", e1)))
	fmt.Println(errkit.ToSlogAttrs(errors.Join(e1, e2)))
	// Output:
	// [message=example1]
	// [message=example3 [example1] cause=[message=example1]]
	// [message=example1
	// example2 cause.1=[message=example1] cause.2=[message=example2]]
}

func ExampleToSlogAttr() {
	e1 := errors.New("example1")
	e2 := errors.New("example2")

	fmt.Println(errkit.ToSlogAttr(e1))
	fmt.Println(errkit.ToSlogAttr(fmt.Errorf("example3 [%w]", e1)))
	fmt.Println(errkit.ToSlogAttr(errors.Join(e1, e2)))
	// Output:
	// error=[message=example1]
	// error=[message=example3 [example1] cause=[message=example1]]
	// error=[message=example1
	// example2 cause.1=[message=example1] cause.2=[message=example2]]
}

func ExampleErrDefinition_New() {
	def := errkit.NewErrDefinition("E123", "KindXXX", "example error. foo=%s bar=%s.", map[string]string{"foo": "bar"}, nil)

	fmt.Println(def.New(nil, "FOO", "BAR").Error())        // With arguments.
	fmt.Println(def.New(nil).Error())                      // No arguments. The message is used as-is.
	fmt.Println(def.New(nil, "FOO").Error())               // Insufficient arguments.
	fmt.Println(def.New(nil, "FOO", "BAR", "BAZ").Error()) // Too many arguments.
	fmt.Println(def.New(io.EOF, "FOO", "BAR").Error())     // With inner error.
	// Output:
	// E123 KindXXX :example error. foo=FOO bar=BAR. (foo=bar)
	// E123 KindXXX :example error. foo=%s bar=%s. (foo=bar)
	// E123 KindXXX :example error. foo=FOO bar=%!s(MISSING). (foo=bar)
	// E123 KindXXX :example error. foo=FOO bar=BAR.%!(EXTRA string=BAZ) (foo=bar)
	// E123 KindXXX :example error. foo=FOO bar=BAR. (foo=bar) [EOF]
}

func ExampleErrDefinition_Match() {
	errNotFound := errkit.NewErrDefinition("E404", "NotFound", "resource not found. id=%s", nil, nil)
	errConflict := errkit.NewErrDefinition("E409", "Conflict", "resource conflicts. id=%s", nil, nil)

	err := errNotFound.New(io.EOF, "user-1")

	fmt.Println(errNotFound.Match(err))                                   // Created from errNotFound.
	fmt.Println(errNotFound.Match(fmt.Errorf("wrapped [%w]", err)))       // Wrapped.
	fmt.Println(errNotFound.Match(errors.Join(io.ErrUnexpectedEOF, err))) // Joined.
	fmt.Println(errConflict.Match(err))                                   // Created from another definition.
	fmt.Println(errNotFound.Match(io.EOF))                                // Not an ErrInstance.
	// Output:
	// true
	// true
	// true
	// false
	// false
}

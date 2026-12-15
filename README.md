<!-- markdownlint-disable MD013 MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-errkit?sort=semver)](https://github.com/aileron-projects/go-errkit/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-errkit.svg)](https://pkg.go.dev/github.com/aileron-projects/go-errkit)
[![Test](https://github.com/aileron-projects/go-errkit/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-errkit/actions/workflows/test.yaml)
[![Wiki](https://img.shields.io/badge/-DeepWiki-grey?logo=github)](https://deepwiki.com/aileron-projects/go-errkit)
[![Insights](https://img.shields.io/badge/-OSS%20Insights-grey?logo=github)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-errkit)

</div>

# go-errkit

**Structured errors for Go, with first-class `log/slog` support.**

go-errkit helps you define errors once (code, kind, message, attributes),
create them anywhere, and log them as structured data.
It works with the standard `errors` package (`errors.Is`, `errors.Unwrap`, `errors.Join`).

## Features

- **Error definitions**: `ErrDefinition` declares an error by code and kind. `ErrInstance` is created from it.
- **Simple errors**: `Error` holds a message, a detail, and a cause. Use `NewError`, or `NewErrorf` to format the detail.
- **slog integration**: every error can be logged as a structured group with `SlogAttr()`.
- **Stack frames**: `NewStack` records the caller's stack frames.
- **Conversion helpers**: `ToMap` and `ToSlogAttrs` work with any `error`, including wrapped and joined errors.
- **Tracing**: set an environment variable to print every error instantiation, for debugging.

## Installation

```sh
go get github.com/aileron-projects/go-errkit
```

## Usage

### Define and create errors

```go
// Code, kind, message format, attributes, and an optional instance ID generator.
var ErrNotFound = errkit.NewErrDefinition(
    "E404", "NotFound", "resource not found. id=%s",
    map[string]string{"type": "client"}, nil,
)

err := ErrNotFound.New(io.EOF, "user-1") // Use NewStack to also record stack frames.

fmt.Println(err)
// E404 NotFound :resource not found. id=user-1 (type=client) [EOF]
```

### Check errors

Use `Match` to check whether an error was created from a definition.
It compares the **code and kind**, and also checks wrapped and joined errors.
The message, attributes, and instance ID are not compared.

```go
ErrNotFound.Match(err)                      // true
ErrNotFound.Match(fmt.Errorf("w: %w", err)) // true. Wrapped errors are also checked.
errors.Is(err, io.EOF)                      // true. The cause is unwrapped.
```

### Log with slog

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.Error("request failed", err.SlogAttr())
// {"time":"...","level":"ERROR","msg":"request failed","error":{"code":"E404","kind":"NotFound","message":"resource not found. id=user-1","attrs":{"type":"client"},"cause":{"message":"EOF"}}}
```

Use `errkit.ToSlogAttr(err)` or `errkit.ToMap(err)` for any `error`, including errors that are not from errkit.

### Simple errors

```go
err := errkit.NewError(io.EOF, "read failed", "file=a.txt")
fmt.Println(err)
// read failed file=a.txt [EOF]

err = errkit.NewErrorf(io.EOF, "read failed", "file=%s", "a.txt") // Format the detail.
fmt.Println(err)
// read failed file=a.txt [EOF]
```

`errors.Is` matches `Error` values by message.

## Environment Variables

| Variable | Description |
| :--- | :--- |
| `GO_ERRKIT_TRACE_ENABLED=1` | Print a trace to stdout each time `ErrDefinition` creates an error. Use it only for debugging. |

## Docs & Examples

- API reference: <https://pkg.go.dev/github.com/aileron-projects/go-errkit>
- [example_test.go](./example_test.go)
- [examples/instantiation/](./examples/instantiation/): creating, logging, and tracing errors

package errkit

import (
	"path"
	"runtime"
	"strconv"
	"strings"
)

// Frame holds the location of a stack frame.
// See also [runtime.Frame].
type Frame struct {
	// Pkg is the Go package path of the caller.
	Pkg string `json:"pkg" msgpack:"pkg" toml:"pkg" xml:"pkg" yaml:"pkg"`
	// File is the file name of the caller without directories.
	// For example, "frame.go".
	File string `json:"file" msgpack:"file" toml:"file" xml:"file" yaml:"file"`
	// Func is the function name of the caller.
	Func string `json:"func" msgpack:"func" toml:"func" xml:"func" yaml:"func"`
	// Line is the line number of the caller.
	Line int `json:"line" msgpack:"line" toml:"line" xml:"line" yaml:"line"`
}

// String returns the frame in the form
// "Pkg:<pkg> File:<file> Func:<func> Line:<line>".
func (f *Frame) String() string {
	var builder strings.Builder
	builder.Grow(80)
	builder.WriteString("Pkg:")
	builder.WriteString(f.Pkg)
	builder.WriteString(" File:")
	builder.WriteString(f.File)
	builder.WriteString(" Func:")
	builder.WriteString(f.Func)
	builder.WriteString(" Line:")
	builder.WriteString(strconv.Itoa(f.Line))
	return builder.String()
}

// callerFrame returns a single caller frame.
func callerFrame(skip int) Frame {
	pc := make([]uintptr, 1)
	n := runtime.Callers(skip+2, pc)
	if n < 1 {
		return Frame{} // No frame to report.
	}
	f, _ := runtime.CallersFrames(pc).Next()
	return frame(f)
}

// callerFrames returns a slice of caller frames.
func callerFrames(skip int) []Frame {
	pcs := make([]uintptr, 64) // Max 64 frames.
	n := runtime.Callers(skip+2, pcs)
	if n < 1 {
		return nil // No frames to report.
	}
	frames := runtime.CallersFrames(pcs[:n])
	fs := make([]Frame, n)
	for i := range n {
		f, _ := frames.Next()
		fs[i] = frame(f)
	}
	return fs
}

// frame converts [runtime.Frame] into [Frame].
// File is set to the base name of the file so that it does not depend on
// the build environment such as absolute paths or the -trimpath flag.
func frame(f runtime.Frame) Frame {
	file := ""
	if f.File != "" {
		file = path.Base(f.File) // runtime uses '/' as the separator on all OS.
	}
	pkg, fn, pkgfn := "", f.Function, f.Function // pkgfn is "<Pkg>.<Func>"
	slash := max(0, strings.LastIndexByte(pkgfn, '/'))
	if dot := strings.IndexByte(pkgfn[slash:], '.'); dot >= 0 {
		pkg, fn = pkgfn[:slash+dot], pkgfn[slash+dot+1:]
	}
	return Frame{
		Pkg:  pkg,
		File: file,
		Line: f.Line,
		Func: fn,
	}
}

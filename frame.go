package errkit

import (
	"net/url"
	"runtime"
	"strconv"
	"strings"
)

// Frame holds the location of a stack frame.
// See also [runtime.Frame].
type Frame struct {
	// Pkg is the import path of the package of the caller's function.
	// For example, "gopkg.in/yaml.v3". It is "main" for the main package.
	Pkg string `json:"pkg" msgpack:"pkg" toml:"pkg" xml:"pkg" yaml:"pkg"`
	// File is the file name of the caller without directories.
	// For example, "frame.go".
	// The file is in the directory of the package Pkg, so Pkg and File
	// identify the file. There are exceptions. A closure inlined into
	// a function of another package has the Pkg of that function.
	// A "//line" directive can specify a file in any directory.
	File string `json:"file" msgpack:"file" toml:"file" xml:"file" yaml:"file"`
	// Func is the function name of the caller without the package path.
	// Methods and closures are included, e.g. "(*T).Method" or "F.func1".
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
// It also keeps the paths of the build machine out of logs.
func frame(f runtime.Frame) Frame {
	// The compiler records file paths with '/' as the separator on all OS,
	// including Windows, so the file name is after the last '/'.
	file := f.File[strings.LastIndexByte(f.File, '/')+1:]
	// f.Function is "<Pkg>.<Func>". The package path cannot contain '.'
	// after the last '/' because the compiler escapes it as "%2e"
	// (e.g. "gopkg.in/yaml%2ev3.Marshal"), so the first '.' after
	// the last '/' separates the package path and the function name.
	pkg, fn := "", f.Function
	slash := max(0, strings.LastIndexByte(fn, '/'))
	if dot := strings.IndexByte(fn[slash:], '.'); dot >= 0 {
		pkg, fn = fn[:slash+dot], fn[slash+dot+1:]
		// The escape format is the same as URL percent-encoding.
		// Malformed escapes are left as-is.
		if p, err := url.PathUnescape(pkg); err == nil {
			pkg = p
		}
	}
	return Frame{
		Pkg:  pkg,
		File: file,
		Line: f.Line,
		Func: fn,
	}
}

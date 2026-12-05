package errkit

import (
	"runtime"
	"strings"
	"testing"

	"github.com/aileron-projects/go-tester"
)

func TestFrame_String(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		f   Frame
		str string
	}{
		"empty": {
			f:   Frame{},
			str: "Pkg: File: Func: Line:0",
		},
		"non empty": {
			f:   Frame{Pkg: "foo/bar", File: "test.go", Func: "testFunc", Line: 100},
			str: "Pkg:foo/bar File:test.go Func:testFunc Line:100",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			tester.AssertEqual(t, tc.str, tc.f.String())
		})
	}
}

func TestCallerFrame(t *testing.T) {
	t.Parallel()
	t.Run("skip=0", func(t *testing.T) {
		fs := callerFrame(0)
		s := fs.String()
		t.Log(s)
		tester.AssertEqual(t, true, strings.Contains(s, "Pkg:github.com/aileron-projects/go-errkit"))
		tester.AssertEqual(t, true, strings.Contains(s, "Func:TestCallerFrame"))
	})
	t.Run("skip=-1", func(t *testing.T) {
		fs := callerFrame(-1)
		s := fs.String()
		t.Log(s)
		tester.AssertEqual(t, true, strings.Contains(s, "Pkg:github.com/aileron-projects/go-errkit"))
		tester.AssertEqual(t, true, strings.Contains(s, "Func:callerFrame"))
	})
	t.Run("skip=1", func(t *testing.T) {
		fs := callerFrame(1)
		s := fs.String()
		t.Log(s)
		tester.AssertEqual(t, true, strings.Contains(s, "Pkg:testing"))
		tester.AssertEqual(t, true, strings.Contains(s, "Func:tRunner"))
	})
	t.Run("skip=-999", func(t *testing.T) {
		fs := callerFrame(-999)
		s := fs.String()
		t.Log(s)
		tester.AssertEqual(t, true, strings.Contains(s, "Pkg:runtime"))
		tester.AssertEqual(t, true, strings.Contains(s, "Func:Callers"))
	})
	t.Run("skip=999", func(t *testing.T) {
		fs := callerFrame(999)
		s := fs.String()
		t.Log(s)
		tester.AssertEqual(t, "Pkg: File: Func: Line:0", s)
	})
}

func TestCallerFrames(t *testing.T) {
	t.Parallel()
	t.Run("skip=0", func(t *testing.T) {
		fs := callerFrames(0)
		t.Log(fs)
		tester.AssertEqual(t, true, len(fs) > 0)
	})
	t.Run("skip=-1", func(t *testing.T) {
		fs := callerFrames(-1)
		t.Log(fs)
		tester.AssertEqual(t, true, len(fs) > 0)
	})
	t.Run("skip=1", func(t *testing.T) {
		fs := callerFrames(1)
		t.Log(fs)
		tester.AssertEqual(t, true, len(fs) > 0)
	})
	t.Run("skip=-999", func(t *testing.T) {
		fs := callerFrames(-999)
		t.Log(fs)
		tester.AssertEqual(t, true, len(fs) > 0)
	})
	t.Run("skip=999", func(t *testing.T) {
		fs := callerFrames(999)
		t.Log(fs)
		tester.AssertEqual(t, 0, len(fs))
	})
}

func TestFrame(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		f    runtime.Frame
		want Frame
	}{
		"empty": {
			f:    runtime.Frame{},
			want: Frame{},
		},
		"absolute path": {
			f:    runtime.Frame{File: "/home/user/go/src/example.com/foo/bar.go", Function: "example.com/foo.Bar", Line: 10},
			want: Frame{Pkg: "example.com/foo", File: "bar.go", Func: "Bar", Line: 10},
		},
		"trimpath": {
			f:    runtime.Frame{File: "example.com/foo/bar.go", Function: "example.com/foo.Bar", Line: 10},
			want: Frame{Pkg: "example.com/foo", File: "bar.go", Func: "Bar", Line: 10},
		},
		"trimpath module version": {
			f:    runtime.Frame{File: "example.com/foo@v1.2.3/bar.go", Function: "example.com/foo.Bar", Line: 10},
			want: Frame{Pkg: "example.com/foo", File: "bar.go", Func: "Bar", Line: 10},
		},
		"main package": {
			f:    runtime.Frame{File: "/tmp/app/main.go", Function: "main.main", Line: 3},
			want: Frame{Pkg: "main", File: "main.go", Func: "main", Line: 3},
		},
		"standard package": {
			f:    runtime.Frame{File: "/usr/local/go/src/runtime/proc.go", Function: "runtime.main", Line: 283},
			want: Frame{Pkg: "runtime", File: "proc.go", Func: "main", Line: 283},
		},
		"method": {
			f:    runtime.Frame{File: "/src/foo/bar.go", Function: "example.com/foo.(*T).M", Line: 1},
			want: Frame{Pkg: "example.com/foo", File: "bar.go", Func: "(*T).M", Line: 1},
		},
		"file only": {
			f:    runtime.Frame{File: "bar.go", Function: "", Line: 1},
			want: Frame{File: "bar.go", Line: 1},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			tester.AssertEqual(t, tc.want, frame(tc.f))
		})
	}
}

func TestCallerFrame_File(t *testing.T) {
	t.Parallel()
	f := callerFrame(0)
	tester.AssertEqual(t, "frame_test.go", f.File)
}

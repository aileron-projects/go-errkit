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
	// Function and File are the values reported by the runtime (go1.26)
	// for the corresponding cases, with and without -trimpath.
	// File is the base name in all cases.
	testCases := map[string]struct {
		f    runtime.Frame
		want Frame
	}{
		"empty": {
			f:    runtime.Frame{},
			want: Frame{},
		},
		"absolute path": {
			f:    runtime.Frame{File: "/home/user/app/foo/bar.go", Function: "example.com/app/foo.Bar", Line: 10},
			want: Frame{Pkg: "example.com/app/foo", File: "bar.go", Func: "Bar", Line: 10},
		},
		"trimpath": {
			f:    runtime.Frame{File: "example.com/app/foo/bar.go", Function: "example.com/app/foo.Bar", Line: 10},
			want: Frame{Pkg: "example.com/app/foo", File: "bar.go", Func: "Bar", Line: 10},
		},
		"package name differs from directory name": {
			f:    runtime.Frame{File: "/home/user/app/bar/foo.go", Function: "example.com/app/bar.F", Line: 10},
			want: Frame{Pkg: "example.com/app/bar", File: "foo.go", Func: "F", Line: 10},
		},
		"main package": {
			f:    runtime.Frame{File: "/home/user/app/main.go", Function: "main.main", Line: 3},
			want: Frame{Pkg: "main", File: "main.go", Func: "main", Line: 3},
		},
		"main package trimpath": {
			f:    runtime.Frame{File: "example.com/app/main.go", Function: "main.main", Line: 3},
			want: Frame{Pkg: "main", File: "main.go", Func: "main", Line: 3},
		},
		"standard package": {
			f:    runtime.Frame{File: "/usr/local/go/src/runtime/proc.go", Function: "runtime.main", Line: 283},
			want: Frame{Pkg: "runtime", File: "proc.go", Func: "main", Line: 283},
		},
		"standard package trimpath": {
			f:    runtime.Frame{File: "runtime/proc.go", Function: "runtime.main", Line: 283},
			want: Frame{Pkg: "runtime", File: "proc.go", Func: "main", Line: 283},
		},
		"value method": {
			f:    runtime.Frame{File: "/src/foo/bar.go", Function: "example.com/foo.T.M", Line: 1},
			want: Frame{Pkg: "example.com/foo", File: "bar.go", Func: "T.M", Line: 1},
		},
		"pointer method": {
			f:    runtime.Frame{File: "/src/foo/bar.go", Function: "example.com/foo.(*T).M", Line: 1},
			want: Frame{Pkg: "example.com/foo", File: "bar.go", Func: "(*T).M", Line: 1},
		},
		"generic func": {
			f:    runtime.Frame{File: "/src/foo/bar.go", Function: "example.com/foo.Gen[...]", Line: 1},
			want: Frame{Pkg: "example.com/foo", File: "bar.go", Func: "Gen[...]", Line: 1},
		},
		"generic type method": {
			f:    runtime.Frame{File: "/src/foo/bar.go", Function: "example.com/foo.G[...].M", Line: 1},
			want: Frame{Pkg: "example.com/foo", File: "bar.go", Func: "G[...].M", Line: 1},
		},
		"closure": {
			f:    runtime.Frame{File: "/src/foo/bar.go", Function: "example.com/foo.Bar.func1", Line: 1},
			want: Frame{Pkg: "example.com/foo", File: "bar.go", Func: "Bar.func1", Line: 1},
		},
		"global closure": {
			f:    runtime.Frame{File: "/src/foo/bar.go", Function: "example.com/foo.init.func1", Line: 1},
			want: Frame{Pkg: "example.com/foo", File: "bar.go", Func: "init.func1", Line: 1},
		},
		"closure inlined into another package": {
			// Known limitation: foo.go is not in the directory of Pkg "main".
			f:    runtime.Frame{File: "/home/user/app/bar/foo.go", Function: "main.main.Clo.func2", Line: 13},
			want: Frame{Pkg: "main", File: "foo.go", Func: "main.Clo.func2", Line: 13},
		},
		"external test package": {
			f:    runtime.Frame{File: "/home/user/app/bar/foo_test.go", Function: "example.com/app/bar_test.TestX", Line: 9},
			want: Frame{Pkg: "example.com/app/bar_test", File: "foo_test.go", Func: "TestX", Line: 9},
		},
		"module cache with version": {
			f:    runtime.Frame{File: "/home/user/go/pkg/mod/gopkg.in/yaml.v3@v3.0.1/encode.go", Function: "gopkg.in/yaml%2ev3.(*encoder).marshal", Line: 1},
			want: Frame{Pkg: "gopkg.in/yaml.v3", File: "encode.go", Func: "(*encoder).marshal", Line: 1},
		},
		"module cache with version trimpath": {
			f:    runtime.Frame{File: "gopkg.in/yaml.v3@v3.0.1/encode.go", Function: "gopkg.in/yaml%2ev3.(*encoder).marshal", Line: 1},
			want: Frame{Pkg: "gopkg.in/yaml.v3", File: "encode.go", Func: "(*encoder).marshal", Line: 1},
		},
		"module cache with upper case": {
			f:    runtime.Frame{File: "/home/user/go/pkg/mod/github.com/!burnt!sushi/toml@v1.6.0/encode.go", Function: "github.com/BurntSushi/toml.(*Encoder).eElement", Line: 1},
			want: Frame{Pkg: "github.com/BurntSushi/toml", File: "encode.go", Func: "(*Encoder).eElement", Line: 1},
		},
		"module cache with upper case trimpath": {
			f:    runtime.Frame{File: "github.com/BurntSushi/toml@v1.6.0/encode.go", Function: "github.com/BurntSushi/toml.(*Encoder).eElement", Line: 1},
			want: Frame{Pkg: "github.com/BurntSushi/toml", File: "encode.go", Func: "(*Encoder).eElement", Line: 1},
		},
		"vendor": {
			f:    runtime.Frame{File: "/home/user/app/vendor/github.com/BurntSushi/toml/encode.go", Function: "github.com/BurntSushi/toml.(*Encoder).eElement", Line: 1},
			want: Frame{Pkg: "github.com/BurntSushi/toml", File: "encode.go", Func: "(*Encoder).eElement", Line: 1},
		},
		"at sign in directory": {
			f:    runtime.Frame{File: "/home/user/app@v2/foo/bar.go", Function: "example.com/app/foo.Bar", Line: 1},
			want: Frame{Pkg: "example.com/app/foo", File: "bar.go", Func: "Bar", Line: 1},
		},
		"line directive": {
			// Known limitation: the directory "generated/" is lost.
			f:    runtime.Frame{File: "generated/template.tmpl", Function: "example.com/app/lined.L", Line: 42},
			want: Frame{Pkg: "example.com/app/lined", File: "template.tmpl", Func: "L", Line: 42},
		},
		"windows path": {
			f:    runtime.Frame{File: "C:/Users/user/app/foo/bar.go", Function: "example.com/app/foo.Bar", Line: 1},
			want: Frame{Pkg: "example.com/app/foo", File: "bar.go", Func: "Bar", Line: 1},
		},
		"dot in last path element": {
			f:    runtime.Frame{File: "/src/x/ab.c.d/p.go", Function: "example.com/x/ab%2ec%2ed.F", Line: 1},
			want: Frame{Pkg: "example.com/x/ab.c.d", File: "p.go", Func: "F", Line: 1},
		},
		"dot in last path element with inlined closure": {
			f:    runtime.Frame{File: "/src/yaml.v3/encode.go", Function: "gopkg.in/yaml%2ev3.(*encoder).marshal.(*encoder).mapv.func1", Line: 1},
			want: Frame{Pkg: "gopkg.in/yaml.v3", File: "encode.go", Func: "(*encoder).marshal.(*encoder).mapv.func1", Line: 1},
		},
		"dot in middle path element": {
			f:    runtime.Frame{File: "/src/a.b/foo/bar.go", Function: "example.com/a.b/foo.Bar", Line: 1},
			want: Frame{Pkg: "example.com/a.b/foo", File: "bar.go", Func: "Bar", Line: 1},
		},
		"symbols in path": {
			f:    runtime.Frame{File: "/src/a+b/bar.go", Function: "example.com/a~b/a+b.Bar", Line: 1},
			want: Frame{Pkg: "example.com/a~b/a+b", File: "bar.go", Func: "Bar", Line: 1},
		},
		"escaped percent": {
			f:    runtime.Frame{File: "/src/foo/bar.go", Function: "example.com/a%25b.Bar", Line: 1},
			want: Frame{Pkg: "example.com/a%b", File: "bar.go", Func: "Bar", Line: 1},
		},
		"malformed escape": {
			f:    runtime.Frame{File: "/src/foo/bar.go", Function: "example.com/b%zzar.F", Line: 1},
			want: Frame{Pkg: "example.com/b%zzar", File: "bar.go", Func: "F", Line: 1},
		},
		"no package": {
			f:    runtime.Frame{File: "bar.go", Function: "F", Line: 1},
			want: Frame{File: "bar.go", Func: "F", Line: 1},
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

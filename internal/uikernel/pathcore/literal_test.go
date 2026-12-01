package pathcore

import "testing"

func TestLiteralRemoteComponents(t *testing.T) {
	for _, v := range []struct{ path, dir, base string }{
		{"/src/../pkg/main.go", "/src/../pkg", "main.go"},
		{"/main.go", "/", "main.go"},
		{`D:\src\..\pkg\main.go`, `D:\src\..\pkg`, "main.go"},
		{`D:\file`, `D:\`, "file"},
		{`\\host\share\trail\`, `\\host\share`, "trail"},
		{"name", ".", "name"},
		{"/", "/", "/"},
		{`C:\`, `C:\`, `C:\`},
		{`\\host\share\`, `\\host\share`, `\\host\share`},
		{`C:/one\two/child`, `C:/one\two`, "child"},
	} {
		if base, dir := LiteralBase(v.path), LiteralDir(v.path); base != v.base || dir != v.dir {
			t.Errorf("%q yields %q in %q", v.path, base, dir)
		}
	}
}

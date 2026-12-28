package main

import "testing"

func TestGopkgInModuleURL(t *testing.T) {
	for _, tc := range []struct{ mod, version, want string }{
		{"gopkg.in/yaml.v3", "v3.0.1", "https://github.com/go-yaml/yaml/blob/v3.0.1/file.go#L42"},
		{"gopkg.in/natefinch/lumberjack.v2", "v2.2.1", "https://github.com/natefinch/lumberjack/blob/v2.2.1/file.go#L42"},
	} {
		t.Run(tc.mod, func(t *testing.T) {
			m, err := findModuleURL(tc.mod, tc.version, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if m.modPath != tc.mod {
				t.Errorf("module path changed to %q", m.modPath)
			}
			got, err := callSiteToURL(callSite{Filename: "file.go", Line: "42"}, m, "", t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestInvalidGopkgInModuleURL(t *testing.T) {
	for _, mod := range []string{"gopkg.in/yaml", "gopkg.in/.v2", "gopkg.in/owner/repo/sub.v1"} {
		if _, err := findModuleURL(mod, "v1.0.0", t.TempDir()); err == nil {
			t.Errorf("accepted invalid path %q", mod)
		}
	}
}

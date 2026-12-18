package cmd

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	build := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	cases := []struct {
		name, ldflags string
		info          *debug.BuildInfo
		ok            bool
		want          string
	}{
		{"ldflags wins", "1.9.0", build("v1.8.0"), true, "1.9.0"},
		{"go install", "0.0.0", build("v1.9.0"), true, "1.9.0"},
		{"local checkout", "0.0.0", build("(devel)"), true, "(devel)"},
		{"no build info", "0.0.0", nil, false, "0.0.0"},
	}
	for _, c := range cases {
		if got := resolveVersion(c.ldflags, c.info, c.ok); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

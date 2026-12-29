package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	info := func(path, version string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Path: path, Version: version}}
	}
	cases := []struct {
		name, linked string
		info         *debug.BuildInfo
		want         string
	}{
		{"source checkout", "", info("rexrun.dev/rex", "(devel)"), developmentVersion},
		{"no build info", "", nil, developmentVersion},
		{"empty module version", "", info("rexrun.dev/rex", ""), developmentVersion},
		{"unexpected module", "", info("example.org/other", "v9.9.9"), developmentVersion},
		{"versioned go install", "", info("rexrun.dev/rex", "v0.6.0"), "0.6.0"},
		{"prerelease go install", "", info("rexrun.dev/rex", "v0.6.0-rc.1"), "0.6.0-rc.1"},
		{"pseudo version", "", info("rexrun.dev/rex", "v0.5.1-0.20261219010000-7d0de28a4a44"), "0.5.1-0.20261219010000-7d0de28a4a44"},
		{"linked release", "0.6.0", info("rexrun.dev/rex", "(devel)"), "0.6.0"},
		{"linked snapshot", "0.6.0-next", info("rexrun.dev/rex", "v0.5.0"), "0.6.0-next"},
		{"linked tag prefix", "v0.6.0", nil, "0.6.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveVersion(tc.linked, tc.info); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

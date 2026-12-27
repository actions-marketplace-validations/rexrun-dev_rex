package main

import (
	"runtime/debug"
	"strings"
)

// A source-tree build is not a tagged release. GoReleaser injects its artifact
// version here; versioned go install builds have the module version in BuildInfo.
const developmentVersion = "0.6.0-dev"

var releaseVersion string

func resolveVersion(linked string, info *debug.BuildInfo) string {
	if linked != "" {
		return strings.TrimPrefix(linked, "v")
	}
	if info != nil && info.Main.Path == "rexrun.dev/rex" && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return developmentVersion
}

func appVersion() string {
	info, _ := debug.ReadBuildInfo()
	return resolveVersion(releaseVersion, info)
}

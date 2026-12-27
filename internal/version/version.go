// Package version says which release a program was built from.
package version

import "runtime/debug"

// Version can be set at link time, for builds that have no git checkout (the
// Docker image): -ldflags "-X github.com/r2b1d1/artp/internal/version.Version=v1.2.3"
var Version string

// String is the version set at link time, else the one Go records from the git
// checkout or from "go install ...@version", else "devel".
func String() string {
	info, ok := debug.ReadBuildInfo()
	recorded := ""
	if ok {
		recorded = info.Main.Version
	}
	return pick(Version, recorded)
}

func pick(linked, recorded string) string {
	switch {
	case linked != "":
		return linked
	case recorded != "" && recorded != "(devel)":
		return recorded
	}
	return "devel"
}

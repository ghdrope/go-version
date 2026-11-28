package version

import (
	"fmt"
	"runtime"
)

// These variables are set at build time using -ldflags.
// Default values are used when running locally (e.g. `go run`).
var (
	Version   = "development"
	GitCommit = "none"
	BuildDate = "unknown"

	goVersion = runtime.Version()
	platform  = runtime.GOOS + "/" + runtime.GOARCH
)

// info represents structured version information.
type info struct {
	Version   string
	GitCommit string
	BuildDate string
	GoVersion string
	Platform  string
}

// get returns the current version information as a struct.
func get() info {
	return info{
		Version:   Version,
		GitCommit: GitCommit,
		BuildDate: BuildDate,
		GoVersion: goVersion,
		Platform:  platform,
	}
}

// string returns a multi-line version string.
func (i info) string() string {
	return fmt.Sprintf(
		"Version   : %s\n"+
			"GitCommit : %s\n"+
			"BuildDate : %s\n"+
			"GoVersion : %s\n"+
			"Platform  : %s",
		i.Version, i.GitCommit, i.BuildDate, i.GoVersion, i.Platform)
}

// short returns only the version, with no label, so it can be used in scripts.
func (i info) short() string {
	return i.Version
}

// String returns full version info directly (helper).
func String() string {
	return get().string()
}

// Short returns only version (helper).
func Short() string {
	return get().short()
}

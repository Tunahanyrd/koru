package app

import "fmt"

var (
	Version   = "devel"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func versionLine() string {
	return fmt.Sprintf("%s %s (commit %s, built %s)", Name, Version, Commit, BuildDate)
}

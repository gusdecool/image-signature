// Package version holds the build version.
package version

// Version is set by the release build.
var Version = "dev"

// IsDev reports whether this is an unversioned development build.
func IsDev() bool { return Version == "dev" || Version == "" }

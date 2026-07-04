// Package version exposes the application version, overridable at build time.
package version

// Version is the application version. It defaults to "dev" and is overwritten
// at build time via -ldflags "-X github.com/draptik/mediplan/internal/version.Version=vX.Y.Z".
var Version = "dev"

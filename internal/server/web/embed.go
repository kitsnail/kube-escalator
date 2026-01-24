//go:build !dev

package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// GetFS returns the embedded file system
func GetFS() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}

// IsEmbedded returns true if using embedded files
func IsEmbedded() bool {
	return true
}

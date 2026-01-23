//go:build dev

package web

import (
	"io/fs"
	"os"
)

// GetFS returns the local file system for development
func GetFS() (fs.FS, error) {
	return os.DirFS("web/kube-escalator-ui/dist"), nil
}

// IsEmbedded returns false in development mode
func IsEmbedded() bool {
	return false
}

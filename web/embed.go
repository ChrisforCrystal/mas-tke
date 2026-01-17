package web

import (
	"embed"
	"io/fs"
)

//go:embed console/dist/*
var distFS embed.FS

// GetUIAssets returns the file system containing the compiled frontend.
// The root of the returned FS will be the 'dist' directory.
func GetUIAssets() (fs.FS, error) {
	return fs.Sub(distFS, "console/dist")
}

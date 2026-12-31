package web

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed static
var embedded embed.FS

//go:embed VERSION
var version string

func Version() string { return strings.TrimSpace(version) }

func Assets() fs.FS {
	assets, err := fs.Sub(embedded, "static")
	if err != nil {
		panic(err)
	}
	return assets
}

// Package webui carries the built web console inside the server binary.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:static
var files embed.FS

func FS() fs.FS { f, _ := fs.Sub(files, "static"); return f }

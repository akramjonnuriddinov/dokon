// Package web holds the built frontend, embedded into the binary so a single
// executable serves the app. `make web` (or the cloud build) copies
// frontend/dist here; without it only the API is served.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var embedded embed.FS

// Dist returns the built frontend, or nil when it was not built in.
func Dist() fs.FS {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil
	}
	return sub
}

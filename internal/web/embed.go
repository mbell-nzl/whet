package web

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
)

//go:embed dist
var embeddedDist embed.FS

// Assets exposes the embedded web UI filesystem to the HTTP server.
var Assets = mustAssets()

func mustAssets() http.FileSystem {
	sub, err := fs.Sub(embeddedDist, "dist")
	if err != nil {
		panic(fmt.Errorf("prepare embedded web assets: %w", err))
	}
	return http.FS(sub)
}

package web

import "embed"

// Dist holds the built React frontend. In development it contains a
// placeholder; the Dockerfile build replaces it with the real production
// bundle from calculator-web/dist.
//
//go:embed all:dist
var Dist embed.FS

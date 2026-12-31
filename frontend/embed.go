// Package frontend holds the built Vue app, so that the server is one file.
package frontend

import "embed"

//go:embed all:dist
var Files embed.FS

package web

import "embed"

// FS holds the built frontend (web/dist). Run `npm run build` in frontend/
// so this contains real assets; .gitkeep keeps the package compiling before that.
//
//go:embed all:dist
var FS embed.FS

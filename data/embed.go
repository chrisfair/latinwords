package data

import "embed"

// FS embeds William Whitaker's public-domain WORDS source files.
//
//go:embed DICTLINE.GEN INFLECTS.LAT ADDONS.LAT UNIQUES.LAT
var FS embed.FS

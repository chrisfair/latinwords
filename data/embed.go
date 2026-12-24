package data

import "embed"

// FS embeds William Whitaker's public-domain WORDS source files along with the
// ecclesiastical and biblical supplement.
//
//go:embed DICTLINE.GEN ECCLESIASTICAL.GEN INFLECTS.LAT ADDONS.LAT UNIQUES.LAT
var FS embed.FS

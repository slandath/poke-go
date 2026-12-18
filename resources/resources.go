package resources

import (
	"embed"
	"io/fs"
)

//go:embed views guides
var files embed.FS

var Views, _ = fs.Sub(files, "views")

// Guides holds the checked-in guide content (markdown) shipped with the app.
var Guides, _ = fs.Sub(files, "guides")

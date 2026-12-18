package features

import (
	"context"

	"go.laravel.com/feature"
)

// Guides gates game guides beyond FireRed. FireRed is always available; any
// additional guide is hidden (404, absent from the guide switcher) until this
// flag is active.
var Guides = feature.Define("guides", func(ctx context.Context, _ feature.Global) (bool, error) {
	return false, nil
})

var All = []feature.Definition{Guides}

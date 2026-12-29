package fit

import (
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/screens"

	"wildfolio"
	"wildfolio/internal/application"
	"wildfolio/internal/infrastructure/guide"
	"wildfolio/internal/ui/layout"
	"wildfolio/internal/ui/paint"
)

// FR-041: what About says of the app and its sources ends above Back, with a blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	kept, err := guide.Load()
	if err != nil {
		t.Fatal(err)
	}
	info, err := screens.NewInfo(screens.Files{
		Manifest: wildfolio.Manifest, Logo: wildfolio.Logo, Subtitle: application.Subtitle, Version: wildfolio.Version,
		Licence: wildfolio.Licence, Address: wildfolio.LicenceAddress, Credits: paint.Credits(kept),
	})
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		g := layout.For(l)
		f.AboutDrawn(paint.New(g, f.Fonts, info.About, nil).About(info.About), g.AboutBack, info.About)
	})
}

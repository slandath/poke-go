// Package guides stores the guide catalog and renders checked-in guide
// markdown into HTML. Content lives in resources/guides and is embedded into
// the binary, so updates ship with the app rather than a database.
package guides

import (
	"io/fs"
	"path"
)

// Guide is one game's guide: its URL slug, display metadata, and navigable
// sections. A flagged guide is only served when the guides feature flag is on.
type Guide struct {
	Slug     string
	Title    string
	Summary  string
	Flagged  bool
	Sections []Section
}

// Section groups pages in the guide navigation. Sequential sections (the
// walkthrough and post-game) get previous/next links between neighbouring
// pages.
type Section struct {
	Title      string
	Sequential bool
	Pages      []PageRef
}

// PageRef identifies a markdown page within a guide. Slug is the path under
// the guide's content directory without the .md extension, and also the URL
// path after the guide slug.
type PageRef struct {
	Slug  string
	Label string
}

// ResolvedPage is a page lookup result including its neighbours in a
// sequential section.
type ResolvedPage struct {
	Guide   Guide
	Section Section
	Page    PageRef
	Prev    *PageRef
	Next    *PageRef
}

// Catalog holds the known guides and their content filesystem.
type Catalog struct {
	fsys   fs.FS
	guides []Guide
}

// NewCatalog returns the built-in guide catalog backed by fsys.
func NewCatalog(fsys fs.FS) *Catalog {
	return &Catalog{fsys: fsys, guides: builtinGuides()}
}

// Guides returns all guides in display order, including flagged ones. Callers
// decide which are available for a request.
func (c *Catalog) Guides() []Guide {
	return append([]Guide(nil), c.guides...)
}

// Find returns the guide with the given slug.
func (c *Catalog) Find(slug string) (Guide, bool) {
	for _, guide := range c.guides {
		if guide.Slug == slug {
			return guide, true
		}
	}

	return Guide{}, false
}

// ResolvePage finds a page by guide and page slug, together with the previous
// and next pages when the page belongs to a sequential section.
func (c *Catalog) ResolvePage(guideSlug, pageSlug string) (ResolvedPage, bool) {
	for _, guide := range c.guides {
		if guide.Slug != guideSlug {
			continue
		}
		for _, section := range guide.Sections {
			for i, page := range section.Pages {
				if page.Slug != pageSlug {
					continue
				}

				resolved := ResolvedPage{Guide: guide, Section: section, Page: page}
				if section.Sequential {
					if i > 0 {
						prev := section.Pages[i-1]
						resolved.Prev = &prev
					}
					if i+1 < len(section.Pages) {
						next := section.Pages[i+1]
						resolved.Next = &next
					}
				}

				return resolved, true
			}
		}
	}

	return ResolvedPage{}, false
}

// HomeSource returns the markdown source for a guide's index page.
func (c *Catalog) HomeSource(guideSlug string) ([]byte, error) {
	return fs.ReadFile(c.fsys, path.Join(guideSlug, "index.md"))
}

// PageSource returns the markdown source for a page in a guide.
func (c *Catalog) PageSource(guideSlug, pageSlug string) ([]byte, error) {
	return fs.ReadFile(c.fsys, path.Join(guideSlug, pageSlug+".md"))
}

// GuideURL returns the URL of a guide's home page.
func GuideURL(guideSlug string) string {
	return "/guides/" + guideSlug
}

// PageURL returns the URL of a page within a guide.
func PageURL(guideSlug, pageSlug string) string {
	return "/guides/" + guideSlug + "/" + pageSlug
}

func builtinGuides() []Guide {
	return []Guide{
		{
			Slug:    "firered",
			Title:   "Pokemon FireRed & LeafGreen",
			Summary: "The complete 10-chapter walkthrough, post-game and Sevii Islands, attack listings, abilities, type chart, and more.",
			Sections: []Section{
				{
					Title:      "Walkthrough",
					Sequential: true,
					Pages: []PageRef{
						{Slug: "walkthrough/first-badge", Label: "1. Beginnings of Your Journey and the First Badge"},
						{Slug: "walkthrough/second-badge", Label: "2. Of Speed, Greed, Crime, and Second Badge Time"},
						{Slug: "walkthrough/third-badge", Label: "3. Partyless Boats, Slaves, and the Third Badge"},
						{Slug: "walkthrough/fourth-badge", Label: "4. There's Evil Afoot! And the Fourth Badge!"},
						{Slug: "walkthrough/fifth-badge", Label: "5. The Long Road to Fuchaia City, Wherein Lies the Fifth Badge"},
						{Slug: "walkthrough/sixth-badge", Label: "6. Crossways of Kanto, More Schemes, and the Sixth Badge"},
						{Slug: "walkthrough/seventh-badge", Label: "7. Empty Mansions, Idiot Questions, and the Seventh Badge"},
						{Slug: "walkthrough/final-badge", Label: "8. Short Trip to the Final Badge"},
						{Slug: "walkthrough/victory-road", Label: "9. The \"Victory\" Road to Indigo Plateau"},
						{Slug: "walkthrough/elite-four", Label: "10. Indigo Plateau and the Elite 4"},
					},
				},
				{
					Title:      "Post-game",
					Sequential: true,
					Pages: []PageRef{
						{Slug: "post-game/endgame-bonus", Label: "End of Game Bonuses"},
						{Slug: "post-game/sevii-islands", Label: "The Sevii Islands Quest"},
						{Slug: "post-game/sevii-bonus", Label: "Sevii Islands Bonuses"},
					},
				},
				{
					Title: "Reference",
					Pages: []PageRef{
						{Slug: "controls", Label: "Controls"},
						{Slug: "version-exclusives", Label: "Version-Exclusive Pokemon"},
						{Slug: "abilities", Label: "Pokemon Abilities"},
						{Slug: "battle-reference", Label: "Battle Reference"},
						{Slug: "type-chart", Label: "Type Attack Chart"},
						{Slug: "natures", Label: "Nature Lists"},
						{Slug: "ev-iv", Label: "EV Training and IV Stats for Dummies"},
						{Slug: "attacks", Label: "The Pokemon Attack Listings"},
						{Slug: "fame-checker", Label: "Fame Checker"},
						{Slug: "faq", Label: "Frequently Asked Questions"},
						{Slug: "about", Label: "About This FAQ"},
					},
				},
			},
		},
		{
			Slug:    "gold",
			Title:   "Pokemon Gold & Silver",
			Summary: "The Johto walkthrough — coming soon.",
			Flagged: true,
		},
	}
}

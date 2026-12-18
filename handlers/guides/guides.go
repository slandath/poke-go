package guides

import (
	"html/template"
	"net/http"
	"strings"

	"go.laravel.com/feature"
	"go.laravel.com/web"

	"app/features"
	"app/resources"
	guidecontent "app/support/guides"
)

var catalog = guidecontent.NewCatalog(resources.Guides)

type guideLinkView struct {
	Slug    string
	Title   string
	Summary string
	URL     string
	Current bool
}

type guidesIndexPage struct {
	Guides []guideLinkView
}

type sidebarPageView struct {
	Label   string
	URL     string
	Current bool
}

type sidebarSectionView struct {
	Title string
	Pages []sidebarPageView
}

type actionView struct {
	Theme string
	Text  string
	URL   string
}

type guideFeatureView struct {
	Title   string
	Details string
}

type pageLinkView struct {
	Title string
	URL   string
}

type guidePageView struct {
	GuideSlug   string
	GuideTitle  string
	Switcher    []guideLinkView
	Sidebar     []sidebarSectionView
	Home        bool
	HeroName    string
	HeroText    string
	HeroTagline string
	Actions     []actionView
	Features    []guideFeatureView
	Content     template.HTML
	Prev        *pageLinkView
	Next        *pageLinkView
}

// Index lists the available guides. Flagged guides appear only while the guides
// feature flag is active.
func Index(r *web.Request) *web.Response {
	available, err := availableGuides(r)
	if err != nil {
		return web.Fail(err)
	}

	views := make([]guideLinkView, 0, len(available))
	for _, guide := range available {
		views = append(views, guideLinkView{
			Slug:    guide.Slug,
			Title:   guide.Title,
			Summary: guide.Summary,
			URL:     guidecontent.GuideURL(guide.Slug),
		})
	}

	return web.View("guides.index", guidesIndexPage{Guides: views})
}

// Show renders a guide's home page.
func Show(r *web.Request) *web.Response {
	return show(r, "")
}

// ShowPage renders one page of a guide, or redirects to the guide home for an
// empty trailing page path.
func ShowPage(r *web.Request) *web.Response {
	guideSlug := r.PathValue("guide")
	pageSlug := strings.Trim(r.PathValue("page"), "/")
	if pageSlug == "" {
		return web.Redirect(guidecontent.GuideURL(guideSlug))
	}

	return show(r, pageSlug)
}

func show(r *web.Request, pageSlug string) *web.Response {
	guideSlug := r.PathValue("guide")
	guide, ok := catalog.Find(guideSlug)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	available, err := availableGuides(r)
	if err != nil {
		return web.Fail(err)
	}
	if !isAvailable(available, guide.Slug) {
		return web.Abort(http.StatusNotFound)
	}

	page := guidePageView{
		GuideSlug:  guide.Slug,
		GuideTitle: guide.Title,
		Switcher:   switcherViews(available, guide.Slug),
	}
	renderer := guidecontent.NewRenderer(guidecontent.GuideURL(guide.Slug))

	var source []byte
	var resolved guidecontent.ResolvedPage
	if pageSlug == "" {
		source, err = catalog.HomeSource(guide.Slug)
		if err != nil {
			return web.Fail(err)
		}
		page.Home = true
	} else {
		resolved, ok = catalog.ResolvePage(guide.Slug, pageSlug)
		if !ok {
			return web.Abort(http.StatusNotFound)
		}
		source, err = catalog.PageSource(guide.Slug, pageSlug)
		if err != nil {
			return web.Fail(err)
		}
		page.Prev = pageLink(guide.Slug, resolved.Prev)
		page.Next = pageLink(guide.Slug, resolved.Next)
	}

	rendered, err := renderer.Render(source)
	if err != nil {
		return web.Fail(err)
	}
	page.Content = rendered.HTML

	if page.Home {
		meta := rendered.FrontMatter
		title := meta.Hero.Name
		if title == "" {
			title = meta.Title
		}
		if title == "" {
			title = guide.Title
		}

		page.GuideTitle = title
		page.HeroName = title
		page.HeroText = meta.Hero.Text
		page.HeroTagline = meta.Hero.Tagline
		for _, action := range meta.Hero.Actions {
			page.Actions = append(page.Actions, actionView{
				Theme: action.Theme,
				Text:  action.Text,
				URL:   guidecontent.RewriteLink(guidecontent.GuideURL(guide.Slug), action.Link),
			})
		}
		for _, feature := range meta.Features {
			page.Features = append(page.Features, guideFeatureView{Title: feature.Title, Details: feature.Details})
		}
		page.Sidebar = sidebarViews(guide, "")
	} else {
		page.Sidebar = sidebarViews(guide, resolved.Page.Slug)
	}

	return web.View("guides.show", page)
}

func availableGuides(r *web.Request) ([]guidecontent.Guide, error) {
	all := catalog.Guides()
	available := make([]guidecontent.Guide, 0, len(all))
	flagActive := false
	flagKnown := false

	for _, guide := range all {
		if guide.Flagged {
			if !flagKnown {
				active, err := feature.Active(r, features.Guides)
				if err != nil {
					return nil, err
				}
				flagActive = active
				flagKnown = true
			}
			if !flagActive {
				continue
			}
		}
		available = append(available, guide)
	}

	return available, nil
}

func isAvailable(available []guidecontent.Guide, slug string) bool {
	for _, guide := range available {
		if guide.Slug == slug {
			return true
		}
	}

	return false
}

func switcherViews(available []guidecontent.Guide, current string) []guideLinkView {
	views := make([]guideLinkView, 0, len(available))
	for _, guide := range available {
		views = append(views, guideLinkView{
			Slug:    guide.Slug,
			Title:   guide.Title,
			Summary: guide.Summary,
			URL:     guidecontent.GuideURL(guide.Slug),
			Current: guide.Slug == current,
		})
	}

	return views
}

func sidebarViews(guide guidecontent.Guide, current string) []sidebarSectionView {
	sections := make([]sidebarSectionView, 0, len(guide.Sections))
	for _, section := range guide.Sections {
		pages := make([]sidebarPageView, 0, len(section.Pages))
		for _, page := range section.Pages {
			pages = append(pages, sidebarPageView{
				Label:   page.Label,
				URL:     guidecontent.PageURL(guide.Slug, page.Slug),
				Current: page.Slug == current,
			})
		}
		sections = append(sections, sidebarSectionView{Title: section.Title, Pages: pages})
	}

	return sections
}

func pageLink(guideSlug string, ref *guidecontent.PageRef) *pageLinkView {
	if ref == nil {
		return nil
	}

	return &pageLinkView{Title: ref.Label, URL: guidecontent.PageURL(guideSlug, ref.Slug)}
}

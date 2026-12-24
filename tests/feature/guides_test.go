package feature_test

import (
	"html"
	"io/fs"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/feature"

	"app/features"
	"app/resources"
	guidecontent "app/support/guides"
)

var guideHrefPattern = regexp.MustCompile(`href="([^"]*)"`)
var guideSrcPattern = regexp.MustCompile(`src="([^"]*)"`)

func guideFileURL(rel string) string {
	rel = strings.TrimSuffix(rel, ".md")
	guide, page, _ := strings.Cut(rel, "/")
	if page == "" || page == "index" {
		return "/guides/" + guide
	}

	return "/guides/" + guide + "/" + page
}

func TestGuidesIndexListsFireRed(t *testing.T) {
	client := signedInClient(t)

	res := client.Get("/guides").AssertOK()
	res.AssertSee("Game guides")
	res.AssertSee("Pokemon FireRed & LeafGreen")
	res.AssertSeeHTML(`href="/guides/firered"`)
	res.AssertSee("The complete 10-chapter walkthrough")
	res.AssertDontSee("Pokemon Gold & Silver")
	res.AssertDontSeeHTML(`href="/guides/gold"`)
}

func TestGuideIndexRendersWalkthroughLinks(t *testing.T) {
	client := signedInClient(t)

	res := client.Get("/guides/firered").AssertOK()
	res.AssertSee("Pokemon FireRed & LeafGreen")
	res.AssertSee("The walkthrough, revived")
	res.AssertSee("Start Chapter 1")
	res.AssertSeeHTML(`href="/guides/firered/walkthrough/first-badge"`)
	res.AssertSeeHTML(`href="/guides/firered/attacks"`)
	res.AssertSeeHTML(`href="/guides/firered/controls"`)
	res.AssertSeeHTML(`href="/guides/firered/type-chart"`)
	res.AssertDontSeeHTML(`href="/walkthrough/first-badge"`)
	res.AssertDontSeeHTML(`href="/controls"`)
	res.AssertDontSeeHTML(`href="/type-chart"`)

	for _, slug := range []string{
		"first-badge", "second-badge", "third-badge", "fourth-badge", "fifth-badge",
		"sixth-badge", "seventh-badge", "final-badge", "victory-road", "elite-four",
	} {
		res.AssertSeeHTML(`href="/guides/firered/walkthrough/` + slug + `"`)
	}
}

func TestEveryCheckedInGuidePageRenders(t *testing.T) {
	client := signedInClient(t)
	feature.Fake(client.Context(), features.Guides, true)

	pages := 0
	err := fs.WalkDir(resources.Guides, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}

		source, err := fs.ReadFile(resources.Guides, path)
		if err != nil {
			return err
		}
		meta, _, err := guidecontent.SplitFrontMatter(source)
		if err != nil {
			return err
		}
		title := meta.Title
		if title == "" {
			title = meta.Hero.Name
		}
		if title == "" {
			t.Errorf("%s has no title in front matter", path)
		}

		url := guideFileURL(path)
		client.Get(url).AssertOK().AssertSee(title)
		pages++

		return nil
	})
	if err != nil {
		t.Fatalf("walking guide content: %v", err)
	}
	if pages < 25 {
		t.Errorf("rendered %d guide files, want at least 25", pages)
	}
}

func TestGuidePagesRenderContainersTablesAndCode(t *testing.T) {
	client := signedInClient(t)

	first := client.Get("/guides/firered/walkthrough/first-badge").AssertOK()
	first.AssertSee("Beginnings of Your Journey and the First Badge")
	first.AssertSee("Where you are")
	first.AssertSee("Pallet Town to Pewter City")
	first.AssertDontSee(":::")
	first.AssertSee("<table>")
	first.AssertSee("</table>")
	first.AssertSee(`<pre><code class="language-text">`)

	typeChart := client.Get("/guides/firered/type-chart").AssertOK()
	typeChart.AssertSee(`<pre><code class="language-text">`)
	typeChart.AssertSee("*Nrm|")
	typeChart.AssertDontSee("<strong>======")

	controls := client.Get("/guides/firered/controls").AssertOK()
	controls.AssertSee(`<pre><code class="language-text">`)
	controls.AssertSee("<table>")
	controls.AssertSee("<th>Button(s)</th>")
}

func TestGuidePagesHavePrevNextWithinWalkthrough(t *testing.T) {
	client := signedInClient(t)

	first := client.Get("/guides/firered/walkthrough/first-badge").AssertOK()
	first.AssertSeeHTML(`href="/guides/firered/walkthrough/second-badge" rel="next"`)
	first.AssertDontSeeHTML(`rel="prev"`)

	second := client.Get("/guides/firered/walkthrough/second-badge").AssertOK()
	second.AssertSeeHTML(`href="/guides/firered/walkthrough/first-badge" rel="prev"`)
	second.AssertSeeHTML(`href="/guides/firered/walkthrough/third-badge" rel="next"`)

	victory := client.Get("/guides/firered/walkthrough/victory-road").AssertOK()
	victory.AssertSeeHTML(`href="/guides/firered/walkthrough/final-badge" rel="prev"`)
	victory.AssertSeeHTML(`href="/guides/firered/walkthrough/elite-four" rel="next"`)

	elite := client.Get("/guides/firered/walkthrough/elite-four").AssertOK()
	elite.AssertSeeHTML(`href="/guides/firered/walkthrough/victory-road" rel="prev"`)
	elite.AssertDontSeeHTML(`rel="next"`)

	reference := client.Get("/guides/firered/type-chart").AssertOK()
	reference.AssertDontSeeHTML(`rel="prev"`)
	reference.AssertDontSeeHTML(`rel="next"`)
}

func TestUnknownGuideAndPageReturn404WithFlagOff(t *testing.T) {
	client := signedInClient(t)

	for _, path := range []string{
		"/guides/unknown",
		"/guides/gold",
		"/guides/gold/walkthrough/first-badge",
		"/guides/firered/unknown",
		"/guides/firered/walkthrough/unknown",
	} {
		client.Get(path).AssertStatus(404)
	}
}

func TestSecondGuideHiddenUntilGuidesFeatureFlagIsOn(t *testing.T) {
	client := signedInClient(t)

	off := client.Get("/guides").AssertOK()
	off.AssertSee("Pokemon FireRed & LeafGreen")
	off.AssertDontSee("Pokemon Gold & Silver")
	off.AssertDontSeeHTML(`href="/guides/gold"`)
	client.Get("/guides/gold").AssertStatus(404)

	feature.Fake(client.Context(), features.Guides, true)

	on := client.Get("/guides").AssertOK()
	on.AssertSee("Pokemon FireRed & LeafGreen")
	on.AssertSee("Pokemon Gold & Silver")
	on.AssertSeeHTML(`href="/guides/gold"`)

	gold := client.Get("/guides/gold").AssertOK()
	gold.AssertSee("Pokemon Gold & Silver")
	gold.AssertSee("Coming soon")
	gold.AssertSeeHTML(`href="/guides/firered"`)
	gold.AssertSeeHTML(`href="/guides/gold" aria-current="page"`)

	fire := client.Get("/guides/firered").AssertOK()
	fire.AssertSee("Pokemon FireRed & LeafGreen")
	fire.AssertSeeHTML(`href="/guides/gold"`)
	fire.AssertSeeHTML(`href="/guides/firered" aria-current="page"`)

	client.Get("/guides/unknown").AssertStatus(404)
}

func TestGuideInternalLinksResolve(t *testing.T) {
	// Don't follow redirects, so a link that redirects is reported instead of
	// passing as the page it lands on. The session cookie is shared.
	client := signedInClient(t).WithoutRedirects()
	// The layout's brand link goes to /, which sends a signed-in user to Teams.
	expectedRedirects := map[string]string{"/": "/teams"}

	// Start with the guide home and every FireRed page in the catalog.
	catalog := guidecontent.NewCatalog(resources.Guides)
	start := []string{"/guides/firered"}
	fireRed, ok := catalog.Find("firered")
	if !ok {
		t.Fatal("firered guide missing from catalog")
	}
	for _, section := range fireRed.Sections {
		for _, page := range section.Pages {
			start = append(start, guidecontent.PageURL(fireRed.Slug, page.Slug))
		}
	}

	type target struct {
		status   int
		body     string
		location string
	}
	fetched := map[string]target{}
	fetch := func(path string) target {
		if got, ok := fetched[path]; ok {
			return got
		}
		res := client.Get(path)
		got := target{status: res.Status, body: res.Body, location: res.Header.Get("Location")}
		fetched[path] = got
		return got
	}

	hrefs := map[string]string{} // path -> raw href (with fragment)
	for _, pageURL := range start {
		res := client.Get(pageURL)
		if res.Status != 200 {
			t.Errorf("GET %s = %d, want 200", pageURL, res.Status)
			continue
		}

		for _, match := range guideHrefPattern.FindAllStringSubmatch(res.Body, -1) {
			raw := html.UnescapeString(match[1])
			u, err := url.Parse(raw)
			if err != nil || u.IsAbs() || u.Host != "" {
				continue
			}
			path := u.Path
			if path == "" {
				path = pageURL
			}
			if !strings.HasPrefix(path, "/") {
				continue
			}
			hrefs[path+"#"+u.Fragment] = raw
			if _, seen := fetched[path]; !seen {
				res := client.Get(path)
				fetched[path] = target{status: res.Status, body: res.Body, location: res.Header.Get("Location")}
			}
		}

		for _, match := range guideSrcPattern.FindAllStringSubmatch(res.Body, -1) {
			raw := html.UnescapeString(match[1])
			u, err := url.Parse(raw)
			if err != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(u.Path, "/guides") {
				continue
			}
			hrefs[u.Path+"#"+u.Fragment] = raw
			if _, seen := fetched[u.Path]; !seen {
				res := client.Get(u.Path)
				fetched[u.Path] = target{status: res.Status, body: res.Body, location: res.Header.Get("Location")}
			}
		}
	}

	guideLinks := 0
	for key, raw := range hrefs {
		path, fragment, _ := strings.Cut(key, "#")
		got, ok := fetched[path]
		if !ok {
			got = fetch(path)
		}
		if want, ok := expectedRedirects[path]; ok {
			if got.status < 300 || got.status > 399 || got.location != want {
				t.Errorf("link %q from guide page: GET %s = %d to %q, want a redirect to %s", raw, path, got.status, got.location, want)
			}
			continue
		}
		if got.status != 200 {
			t.Errorf("link %q from guide page: GET %s = %d, want 200", raw, path, got.status)
			continue
		}
		if fragment != "" && !strings.Contains(got.body, `id="`+fragment+`"`) {
			t.Errorf("link %q: target %s has no id %q", raw, path, fragment)
		}
		if strings.HasPrefix(path, "/guides") {
			guideLinks++
		}
	}

	if guideLinks < 20 {
		t.Errorf("checked only %d guide links, want at least 20", guideLinks)
	}
	for _, required := range []string{
		"/guides/firered",
		"/guides/firered/walkthrough/first-badge",
		"/guides/firered/type-chart",
		"/guides/firered/version-exclusives",
		"/guides/firered/post-game/endgame-bonus",
		"/guides/firered/post-game/sevii-islands",
		"/guides/firered/post-game/sevii-bonus",
	} {
		found := false
		for key := range hrefs {
			if strings.HasPrefix(key, required+"#") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected a guide link to %s", required)
		}
	}
}

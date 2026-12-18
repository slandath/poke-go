package guides_test

import (
	"strings"
	"testing"

	"app/support/guides"
)

func TestRenderFixtureEscapesHTMLAndRendersTables(t *testing.T) {
	source := `---
title: "Fixture Guide"
hero:
  name: "Fixture Hero"
---

# Fixture Guide

A [guide link](/somewhere#anchor), an [app link](/guides), and an [external link](https://example.com).

| Move | Power |
| --- | --- |
| Thunderbolt | 90 |

` + "```go\nfmt.Println(\"<script>alert('code')\"</script>)\n```" + `

<script>alert("raw block")</script>

Inline <script>alert("raw inline")</script> HTML.

::: info Where you are
Pallet Town. **Goal:** the Boulder Badge.
:::
`

	rendered, err := guides.NewRenderer("/guides/fixture").Render([]byte(source))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	html := string(rendered.HTML)

	if rendered.FrontMatter.Title != "Fixture Guide" {
		t.Errorf("front matter title = %q, want Fixture Guide", rendered.FrontMatter.Title)
	}
	for _, want := range []string{
		`<h1 id="fixture-guide">Fixture Guide</h1>`,
		"<table>",
		"<th>Move</th>",
		"<th>Power</th>",
		"<td>Thunderbolt</td>",
		"<td>90</td>",
		`href="/guides/fixture/somewhere#anchor"`,
		`href="/guides"`,
		`href="https://example.com"`,
		"<pre><code class=\"language-go\">",
		`&lt;script&gt;alert('code')&quot;&lt;/script&gt;)`,
		"<blockquote>",
		"<strong>Where you are</strong>",
		"<strong>Goal:</strong> the Boulder Badge.",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered HTML missing %q:\n%s", want, html)
		}
	}

	if strings.Contains(html, "<script") || strings.Contains(html, "</script") || strings.Contains(html, "raw block") {
		t.Errorf("raw HTML passed through:\n%s", html)
	}
	if strings.Contains(html, ":::") {
		t.Errorf("container syntax leaked into output:\n%s", html)
	}
	if !strings.Contains(html, "<!-- raw HTML omitted -->") {
		t.Errorf("expected goldmark to omit raw HTML:\n%s", html)
	}
}

func TestRenderWithoutFrontMatter(t *testing.T) {
	rendered, err := guides.NewRenderer("/guides/fixture").Render([]byte("## Soundproof Attacks\n\nText.\n"))
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	html := string(rendered.HTML)

	if rendered.FrontMatter.Title != "" {
		t.Errorf("front matter title = %q, want empty", rendered.FrontMatter.Title)
	}
	if !strings.Contains(html, `<h2 id="soundproof-attacks">Soundproof Attacks</h2>`) {
		t.Errorf("auto heading id missing:\n%s", html)
	}
}

func TestRenderRejectsUnterminatedFrontMatter(t *testing.T) {
	if _, err := guides.NewRenderer("").Render([]byte("---\ntitle: broken\n")); err == nil {
		t.Fatal("expected an error for unterminated front matter")
	}
}

func TestRewriteLink(t *testing.T) {
	cases := []struct {
		prefix, destination, want string
	}{
		{"/guides/firered", "/abilities#soundproof", "/guides/firered/abilities#soundproof"},
		{"/guides/firered", "/walkthrough/first-badge", "/guides/firered/walkthrough/first-badge"},
		{"/guides/firered", "/", "/guides/firered"},
		{"/guides/firered", "/guides", "/guides"},
		{"/guides/firered", "/guides/gold", "/guides/gold"},
		{"/guides/firered", "https://example.com", "https://example.com"},
		{"/guides/firered", "//cdn.example.com/x", "//cdn.example.com/x"},
		{"/guides/firered", "#section", "#section"},
		{"", "/abilities", "/abilities"},
	}
	for _, tc := range cases {
		if got := guides.RewriteLink(tc.prefix, tc.destination); got != tc.want {
			t.Errorf("RewriteLink(%q, %q) = %q, want %q", tc.prefix, tc.destination, got, tc.want)
		}
	}
}

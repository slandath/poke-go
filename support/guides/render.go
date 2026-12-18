package guides

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"go.yaml.in/yaml/v3"
)

// FrontMatter is the optional YAML block at the top of a guide markdown file.
type FrontMatter struct {
	Title    string    `yaml:"title"`
	Layout   string    `yaml:"layout"`
	Hero     Hero      `yaml:"hero"`
	Features []Feature `yaml:"features"`
}

// Hero is the landing-page copy used by a guide's index.md.
type Hero struct {
	Name    string       `yaml:"name"`
	Text    string       `yaml:"text"`
	Tagline string       `yaml:"tagline"`
	Actions []HeroAction `yaml:"actions"`
}

// HeroAction is a call-to-action link in a guide's hero.
type HeroAction struct {
	Theme string `yaml:"theme"`
	Text  string `yaml:"text"`
	Link  string `yaml:"link"`
}

// Feature is a highlight shown on a guide's landing page.
type Feature struct {
	Title   string `yaml:"title"`
	Details string `yaml:"details"`
}

// Rendered is the result of rendering one markdown source.
type Rendered struct {
	FrontMatter FrontMatter
	HTML        template.HTML
}

// Renderer converts guide markdown to safe HTML. Root-relative documentation
// links are rewritten to live under the guide's URL prefix. Raw HTML is never
// passed through; code spans and fences are escaped by the renderer.
type Renderer struct {
	markdown goldmark.Markdown
}

// NewRenderer returns a renderer whose root-relative markdown links are
// prefixed with linkPrefix, such as "/guides/firered".
func NewRenderer(linkPrefix string) *Renderer {
	return &Renderer{
		markdown: goldmark.New(
			goldmark.WithExtensions(extension.GFM),
			goldmark.WithParserOptions(
				parser.WithAutoHeadingID(),
				parser.WithASTTransformers(util.Prioritized(&linkRewriter{prefix: linkPrefix}, 100)),
			),
		),
	}
}

// Render strips front matter, expands VitePress-style callout containers, and
// renders the markdown body to HTML.
func (r *Renderer) Render(source []byte) (Rendered, error) {
	meta, body, err := SplitFrontMatter(source)
	if err != nil {
		return Rendered{}, err
	}

	var out bytes.Buffer
	if err := r.markdown.Convert(expandContainers(body), &out); err != nil {
		return Rendered{}, fmt.Errorf("guides: rendering markdown: %w", err)
	}

	return Rendered{FrontMatter: meta, HTML: template.HTML(out.String())}, nil
}

// SplitFrontMatter parses and removes a leading YAML front matter block. A
// source without front matter is returned unchanged with zero metadata.
func SplitFrontMatter(source []byte) (FrontMatter, []byte, error) {
	normalized := strings.ReplaceAll(string(source), "\r\n", "\n")
	if !strings.HasPrefix(normalized, "---\n") {
		return FrontMatter{}, []byte(normalized), nil
	}

	rest := normalized[len("---\n"):]
	var raw, body string
	switch end := strings.Index(rest, "\n---\n"); {
	case end >= 0:
		raw = rest[:end]
		body = rest[end+len("\n---\n"):]
	case strings.HasSuffix(rest, "\n---"):
		raw = strings.TrimSuffix(rest, "\n---")
	default:
		return FrontMatter{}, nil, fmt.Errorf("guides: unterminated front matter")
	}

	var meta FrontMatter
	if err := yaml.Unmarshal([]byte(raw), &meta); err != nil {
		return FrontMatter{}, nil, fmt.Errorf("guides: parsing front matter: %w", err)
	}

	return meta, []byte(body), nil
}

// RewriteLink maps a root-relative documentation link (such as /abilities or
// /battle-reference#soundproof-attacks) under prefix. App links already under
// /guides and absolute URLs are left alone.
func RewriteLink(prefix, destination string) string {
	if prefix == "" || destination == "" {
		return destination
	}
	if destination == "/" {
		return strings.TrimSuffix(prefix, "/")
	}
	if !strings.HasPrefix(destination, "/") || strings.HasPrefix(destination, "//") || strings.HasPrefix(destination, "/guides") {
		return destination
	}

	return strings.TrimSuffix(prefix, "/") + destination
}

type linkRewriter struct {
	prefix string
}

func (t *linkRewriter) Transform(node *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch link := n.(type) {
		case *ast.Link:
			link.Destination = []byte(RewriteLink(t.prefix, string(link.Destination)))
		case *ast.Image:
			link.Destination = []byte(RewriteLink(t.prefix, string(link.Destination)))
		}

		return ast.WalkContinue, nil
	})
}

// expandContainers turns VitePress-style callouts into blockquotes:
//
//	::: info Where you are
//	Text
//	:::
//
// becomes a quote with a bold "Where you are" heading. Lines inside fenced
// code blocks are never touched.
func expandContainers(body []byte) []byte {
	lines := strings.Split(string(body), "\n")
	out := make([]string, 0, len(lines))
	inFence := false
	inContainer := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			out = append(out, line)
			continue
		}

		if !inFence && strings.HasPrefix(trimmed, ":::") {
			content := strings.TrimSpace(strings.TrimPrefix(trimmed, ":::"))
			if !inContainer {
				inContainer = true
				if content != "" {
					title := content
					if kind, rest, ok := strings.Cut(content, " "); ok && isContainerKind(kind) {
						title = strings.TrimSpace(rest)
					}
					if title != "" {
						out = append(out, "> **"+title+"**", ">")
					}
				}
				continue
			}

			inContainer = false
			out = append(out, "")
			continue
		}

		if inContainer {
			if trimmed == "" {
				out = append(out, ">")
			} else {
				out = append(out, "> "+line)
			}
			continue
		}

		out = append(out, line)
	}

	return []byte(strings.Join(out, "\n"))
}

func isContainerKind(kind string) bool {
	switch kind {
	case "info", "tip", "warning", "danger", "details", "note", "caution":
		return true
	default:
		return false
	}
}

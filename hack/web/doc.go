package main

import (
	"bytes"
	"fmt"
	"html"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/mandelsoft/picture/pkg/help"
)

const raw = "https://github.com/mandelsoft/picture/raw/main/"

// writeDoc renders the documentation (README.md, or the README.md of a
// library entry) as HTML page for the documentation view of the editor: the
// headings get the anchors of GitHub (the anchors of the help), relative
// links refer to the repository, links to the documentation shown in the
// view (README.md, lib/std/<name>/README.md) stay in the view; from is the
// path in the repository, page the path of the page in the web directory
// dir.
func writeDoc(from, dir, page string) error {
	src, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		// the explicit anchors of mdref (<a id="name"></a>) are kept, the
		// headings get the anchors of GitHub (for headings without explicit
		// anchor)
		goldmark.WithParserOptions(parser.WithAutoHeadingID(), parser.WithASTTransformers(util.Prioritized(links{dir: path.Dir(from), page: path.Dir(page)}, 100))),
		goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
	)
	var body bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(&githubIDs{seen: map[string]int{}}))
	if err := md.Convert(src, &body, parser.WithContext(ctx)); err != nil {
		return err
	}
	doc := fmt.Sprintf(docPage, html.EscapeString(help.Repository+from), rawImages(body.String(), path.Dir(from)))
	to := filepath.Join(dir, filepath.FromSlash(page))
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, []byte(doc), 0o644)
}

// rawImages lets the relative images of HTML in a document (<img src=...>,
// for example centered images and the logo) refer to the repository, like
// the Markdown images (see links).
func rawImages(body, dir string) string {
	return imgSrc.ReplaceAllStringFunc(body, func(m string) string {
		sub := imgSrc.FindStringSubmatch(m)
		d := sub[2]
		if d == "" || strings.HasPrefix(d, "#") || strings.Contains(d, "://") || strings.HasPrefix(d, "data:") {
			return m
		}
		return sub[1] + raw + path.Join(dir, d) + `"`
	})
}

var imgSrc = regexp.MustCompile(`(<img\b[^>]*?\ssrc=")([^"]*)"`)

// githubIDs generates the anchors of headings like GitHub.
type githubIDs struct {
	seen map[string]int
}

var mdLinkText = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

func (g *githubIDs) Generate(value []byte, _ ast.NodeKind) []byte {
	t := mdLinkText.ReplaceAllString(string(value), "$1")
	var b strings.Builder
	for _, r := range strings.ToLower(t) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	id := b.String()
	if n := g.seen[id]; n > 0 {
		g.seen[id]++
		return []byte(fmt.Sprintf("%s-%d", id, n))
	}
	g.seen[id] = 1
	return []byte(id)
}

func (g *githubIDs) Put(value []byte) { g.seen[string(value)]++ }

// links lets relative links refer to the repository (images to the raw
// files), and opens other documents in a new window; links to the pages of
// the documentation view stay in it. dir is the directory of the document
// in the repository, page the one of the page in the web directory.
type links struct {
	dir, page string
}

// docPages are the pages of the documentation view by the paths of their
// documents in the repository (path.Match patterns).
var docPages = []struct{ doc, page string }{
	{"README.md", "doc.html"},
	{"lib/std/*/README.md", ""}, // README.html beside the library
}

// inView returns the URL of the page of a repository document relative to
// the page of the view, "" for other documents.
func (t links) inView(doc string) string {
	for _, p := range docPages {
		if ok, _ := path.Match(p.doc, doc); ok {
			target := p.page
			if target == "" {
				target = strings.TrimSuffix(doc, ".md") + ".html"
			}
			return relPath(t.page, target)
		}
	}
	return ""
}

// relPath returns the path of target relative to the directory from (both
// slash separated, relative to the same root).
func relPath(from, target string) string {
	f := strings.Split(path.Clean(from), "/")
	g := strings.Split(target, "/")
	if path.Clean(from) == "." {
		f = nil
	}
	i := 0
	for i < len(f) && i < len(g)-1 && f[i] == g[i] {
		i++
	}
	return strings.Repeat("../", len(f)-i) + strings.Join(g[i:], "/")
}

func (t links) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	relative := func(d string) bool {
		return d != "" && !strings.HasPrefix(d, "#") && !strings.Contains(d, "://") && !strings.HasPrefix(d, "mailto:")
	}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch l := n.(type) {
		case *ast.Link:
			d := string(l.Destination)
			if relative(d) {
				p, anchor, _ := strings.Cut(d, "#")
				p = path.Join(t.dir, p)
				if v := t.inView(p); v != "" {
					if anchor != "" {
						v += "#" + anchor
					}
					l.Destination = []byte(v)
					break
				}
				l.Destination = []byte(help.Repository + path.Join(t.dir, d))
			}
			if !strings.HasPrefix(d, "#") {
				l.SetAttributeString("target", []byte("_blank"))
				l.SetAttributeString("rel", []byte("noopener"))
			}
		case *ast.Image:
			if d := string(l.Destination); relative(d) {
				l.Destination = []byte(raw + path.Join(t.dir, d))
			}
		}
		return ast.WalkContinue, nil
	})
}

const docPage = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>picture documentation</title>
<!-- generated by make web (hack/web) from README.md (%s) -->
<style>
  body { font: 14px/1.55 system-ui, -apple-system, "Segoe UI", sans-serif; color: #1f2328; margin: 0; padding: 16px 22px 40vh; max-width: 980px; }
  h1, h2 { border-bottom: 1px solid #d8dde3; padding-bottom: .25em; }
  h1, h2, h3, h4 { margin: 1.3em 0 .5em; line-height: 1.25; scroll-margin-top: 8px; }
  :target { background: #fff8c5; border-radius: 4px; }
  a { color: #2f6fb3; text-decoration: none; }
  a:hover { text-decoration: underline; }
  code { font: 12.5px ui-monospace, SFMono-Regular, Consolas, monospace; background: #f3f4f6; padding: .1em .35em; border-radius: 4px; }
  /* wide code blocks and tables widen the page: it scrolls horizontally
     as a whole (a scroll bar of the block itself is at its end, often
     out of view) */
  pre { background: #f6f8fa; padding: 10px 12px; border-radius: 6px; width: max-content; min-width: calc(100%% - 24px); }
  pre code { background: none; padding: 0; }
  table { border-collapse: collapse; margin: .6em 0; }
  th, td { border: 1px solid #d8dde3; padding: 4px 9px; vertical-align: top; }
  th { background: #f6f8fa; text-align: left; }
  img { max-width: 100%%; }
</style>
</head>
<body>
%s
</body>
</html>
`

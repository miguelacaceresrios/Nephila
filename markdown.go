package main

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	emoji "github.com/yuin/goldmark-emoji"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// El mismo parser servirá después para el motor de revisión, así las líneas
// que marque coinciden con lo que se ve en la vista previa.
var markdown = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM, // tablas, task lists, tachado, autolinks
		extension.Footnote,
		emoji.Emoji, // :rocket:
		highlighting.NewHighlighting(
			highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
		),
	),
	goldmark.WithParserOptions(
		parser.WithAutoHeadingID(),
		parser.WithASTTransformers(util.Prioritized(alertTransformer{}, 100)),
	),
	goldmark.WithRendererOptions(
		html.WithUnsafe(), // el HTML crudo se deja pasar aquí y se limpia en sanitize
		renderer.WithNodeRenderers(util.Prioritized(alertRenderer{}, 100)),
	),
)

// renderMarkdown convierte un README en HTML listo para mostrar: ya
// sanitizado, con anclas como las de GitHub.
func renderMarkdown(src []byte) (string, error) {
	var buf bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(&githubIDs{used: map[string]int{}}))
	if err := markdown.Convert(src, &buf, parser.WithContext(ctx)); err != nil {
		return "", err
	}
	return sanitizer.Sanitize(buf.String()), nil
}

// ---- Sanitizado ----

// sanitizer deja pasar lo que GitHub permite en un README (alineación,
// tamaños de imagen, <details>, checkboxes de task lists…) y quita scripts,
// estilos, iframes y manejadores de eventos. La vista previa corre en una
// ventana que puede hablar con Go, así que esto no es opcional.
var sanitizer = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowAttrs("class").Globally()
	p.AllowAttrs("id").OnElements("h1", "h2", "h3", "h4", "h5", "h6", "a", "li", "sup", "section")
	p.AllowAttrs("align").OnElements("p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "img", "td", "th")
	p.AllowAttrs("width", "height").OnElements("img")
	p.AllowElements("details", "summary", "kbd", "picture")
	p.AllowAttrs("open").OnElements("details")
	p.AllowElements("input")
	p.AllowAttrs("type").Matching(regexp.MustCompile(`^checkbox$`)).OnElements("input")
	p.AllowAttrs("checked", "disabled").OnElements("input")
	return p
}()

// ---- Anclas como las de GitHub ----

// githubIDs genera los IDs de los títulos con el mismo algoritmo que GitHub
// (github-slugger): minúsculas, se quita la puntuación, cada espacio pasa a
// ser un guion y los repetidos llevan -1, -2…
type githubIDs struct{ used map[string]int }

func (g *githubIDs) Generate(value []byte, _ ast.NodeKind) []byte {
	base := githubSlug(string(value))
	id := base
	if n, seen := g.used[base]; seen {
		for {
			n++
			id = fmt.Sprintf("%s-%d", base, n)
			if _, taken := g.used[id]; !taken {
				break
			}
		}
		g.used[base] = n
	}
	g.used[id] = 0
	return []byte(id)
}

func (g *githubIDs) Put(value []byte) { g.used[string(value)] = 0 }

func githubSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r == ' ':
			b.WriteRune('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ---- Alertas: > [!NOTE] ----

var alertMarker = regexp.MustCompile(`(?i)^\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]$`)

var kindAlert = ast.NewNodeKind("Alert")

type alertNode struct {
	ast.BaseBlock
	kind string // note, tip, important, warning, caution
}

func (n *alertNode) Kind() ast.NodeKind { return kindAlert }

func (n *alertNode) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, map[string]string{"kind": n.kind}, nil)
}

// alertTransformer convierte un blockquote cuya primera línea es [!NOTE]
// (o TIP, IMPORTANT, WARNING, CAUTION) en una alerta, como hace GitHub.
type alertTransformer struct{}

func (alertTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var quotes []*ast.Blockquote
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if q, ok := n.(*ast.Blockquote); ok && entering {
			quotes = append(quotes, q)
		}
		return ast.WalkContinue, nil
	})
	for _, q := range quotes {
		p, ok := q.FirstChild().(*ast.Paragraph)
		if !ok || p.Lines().Len() == 0 {
			continue
		}
		first := p.Lines().At(0)
		m := alertMarker.FindStringSubmatch(strings.TrimSpace(string(first.Value(src))))
		if m == nil {
			continue
		}
		// Quitar el marcador: los nodos de texto de la primera línea.
		for c := p.FirstChild(); c != nil; {
			t, ok := c.(*ast.Text)
			if !ok || t.Segment.Start >= first.Stop {
				break
			}
			next := c.NextSibling()
			p.RemoveChild(p, c)
			c = next
		}
		if p.ChildCount() == 0 {
			q.RemoveChild(q, p)
		}
		alert := &alertNode{kind: strings.ToLower(m[1])}
		for c := q.FirstChild(); c != nil; {
			next := c.NextSibling()
			alert.AppendChild(alert, c)
			c = next
		}
		q.Parent().ReplaceChild(q.Parent(), q, alert)
	}
}

type alertRenderer struct{}

func (alertRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindAlert, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		a := n.(*alertNode)
		if entering {
			title := strings.ToUpper(a.kind[:1]) + a.kind[1:]
			fmt.Fprintf(w, "<div class=\"markdown-alert markdown-alert-%s\">\n<p class=\"markdown-alert-title\">%s</p>\n", a.kind, title)
		} else {
			w.WriteString("</div>\n")
		}
		return ast.WalkContinue, nil
	})
}

// ---- CSS del resaltado ----

// highlightCSS son las clases de chroma con el estilo "github".
var highlightCSS = func() string {
	var b bytes.Buffer
	_ = chromahtml.New(chromahtml.WithClasses(true)).WriteCSS(&b, styles.Get("github"))
	return b.String()
}()

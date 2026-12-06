package main

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// ---- Modelo ----

// Edit reemplaza src[From:To] por Insert. Los offsets son en bytes sobre el
// texto que se revisó (sin BOM y con saltos \n, como lo ve el editor).
type Edit struct {
	From   int    `json:"from"`
	To     int    `json:"to"`
	Insert string `json:"insert"`
}

// Fix es el arreglo automático de una regla: una o más ediciones.
type Fix struct {
	Label string `json:"label"`
	Edits []Edit `json:"edits"`
}

// Issue es un problema que encontró una regla.
type Issue struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"` // error, warning, info
	Line     int    `json:"line"`     // desde 1
	Message  string `json:"message"`
	Fix      *Fix   `json:"fix,omitempty"`
}

const (
	sevError   = "error"
	sevWarning = "warning"
	sevInfo    = "info"
)

// ---- Motor ----

type heading struct {
	level     int
	id        string
	text      string
	pos       int  // inicio de la línea
	atx       bool // # Título (y no subrayado con === / ---)
	hashStart int
	hashEnd   int
	node      *ast.Heading
}

type linter struct {
	src        []byte
	repo       string // ruta del repo, para revisar archivos; vacía = no se revisan
	doc        ast.Node
	lineStarts []int
	headings   []heading
	anchors    map[string]bool // ids válidos para #enlaces, en minúsculas
	issues     []Issue
}

// lintMarkdown revisa un README y devuelve sus problemas ordenados por línea.
// Usa el mismo parser que la vista previa, así las anclas son las mismas.
func lintMarkdown(src []byte, repoPath string) []Issue {
	ctx := parser.NewContext(parser.WithIDs(&githubIDs{used: map[string]int{}}))
	l := &linter{
		src:     src,
		repo:    repoPath,
		doc:     markdown.Parser().Parse(text.NewReader(src), parser.WithContext(ctx)),
		anchors: map[string]bool{},
	}
	l.lineStarts = []int{0}
	for i, b := range src {
		if b == '\n' {
			l.lineStarts = append(l.lineStarts, i+1)
		}
	}
	l.collect()

	l.headingJumps()
	l.links()
	l.codeWithoutLanguage()
	l.htmlImagesWithoutAlt()
	l.tableOfContents()
	l.trailingSpaces()
	l.finalNewline()

	sort.SliceStable(l.issues, func(i, j int) bool { return l.issues[i].Line < l.issues[j].Line })
	if l.issues == nil {
		return []Issue{}
	}
	return l.issues
}

func (l *linter) add(rule, sev string, pos int, msg string, fix *Fix) {
	l.issues = append(l.issues, Issue{Rule: rule, Severity: sev, Line: l.line(pos), Message: msg, Fix: fix})
}

func (l *linter) line(pos int) int {
	return sort.Search(len(l.lineStarts), func(i int) bool { return l.lineStarts[i] > pos })
}

func (l *linter) lineStart(pos int) int { return l.lineStarts[l.line(pos)-1] }

func (l *linter) lineEnd(pos int) int {
	if i := bytes.IndexByte(l.src[pos:], '\n'); i >= 0 {
		return pos + i
	}
	return len(l.src)
}

// ---- Recolección: títulos y anclas ----

var htmlAnchor = regexp.MustCompile(`(?i)\b(?:id|name)\s*=\s*["']([^"']+)["']`)

func (l *linter) collect() {
	_ = ast.Walk(l.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Heading:
			if n.Lines().Len() == 0 {
				return ast.WalkContinue, nil // título vacío: "##" solo
			}
			h := heading{level: n.Level, text: plainText(n, l.src), node: n}
			if id, ok := n.AttributeString("id"); ok {
				if b, ok := id.([]byte); ok {
					h.id = string(b)
				}
			}
			h.pos = l.lineStart(n.Lines().At(0).Start)
			i := h.pos
			for i < len(l.src) && i-h.pos < 3 && l.src[i] == ' ' {
				i++
			}
			if i < len(l.src) && l.src[i] == '#' {
				h.atx, h.hashStart = true, i
				for i < len(l.src) && l.src[i] == '#' {
					i++
				}
				h.hashEnd = i
			}
			l.headings = append(l.headings, h)
			l.anchors[strings.ToLower(h.id)] = true
		case *ast.HTMLBlock, *ast.RawHTML:
			for _, m := range htmlAnchor.FindAllSubmatch(l.rawHTML(n), -1) {
				l.anchors[strings.ToLower(string(m[1]))] = true
			}
		}
		return ast.WalkContinue, nil
	})
}

// rawHTML devuelve el texto fuente de un bloque o un trozo de HTML crudo.
func (l *linter) rawHTML(n ast.Node) []byte {
	var segs *text.Segments
	switch n := n.(type) {
	case *ast.HTMLBlock:
		segs = n.Lines()
	case *ast.RawHTML:
		segs = n.Segments
	default:
		return nil
	}
	var b []byte
	for i := 0; i < segs.Len(); i++ {
		seg := segs.At(i)
		b = append(b, seg.Value(l.src)...)
	}
	return b
}

func (l *linter) rawHTMLStart(n ast.Node) int {
	switch n := n.(type) {
	case *ast.HTMLBlock:
		if n.Lines().Len() > 0 {
			return n.Lines().At(0).Start
		}
	case *ast.RawHTML:
		if n.Segments.Len() > 0 {
			return n.Segments.At(0).Start
		}
	}
	return l.pos(n)
}

// plainText es el texto de un nodo sin marcas (lo que GitHub usa para el ancla).
func plainText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch c := c.(type) {
		case *ast.Text:
			b.Write(c.Segment.Value(src))
			if c.SoftLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(c.Value)
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

// pos es la posición aproximada de un nodo: su primer texto, o si no tiene,
// el inicio del bloque que lo contiene.
func (l *linter) pos(n ast.Node) int {
	found := -1
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering {
			found = t.Segment.Start
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	if found >= 0 {
		return found
	}
	for p := n; p != nil; p = p.Parent() {
		if p.Type() == ast.TypeBlock && p.Lines() != nil && p.Lines().Len() > 0 {
			return p.Lines().At(0).Start
		}
	}
	return 0
}

// ---- Regla: saltos en la jerarquía de títulos ----

func (l *linter) headingJumps() {
	prev := 0
	for _, h := range l.headings {
		if prev > 0 && h.level > prev+1 {
			var fix *Fix
			if h.atx {
				want := prev + 1
				fix = &Fix{
					Label: fmt.Sprintf("Cambiar a %s", strings.Repeat("#", want)),
					Edits: []Edit{{From: h.hashStart, To: h.hashEnd, Insert: strings.Repeat("#", want)}},
				}
			}
			l.add("titulos-saltos", sevWarning, h.pos,
				fmt.Sprintf("Salto de título: de nivel %d a nivel %d", prev, h.level), fix)
		}
		prev = h.level
	}
}

// ---- Reglas de enlaces e imágenes ----

var hasScheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)

func (l *linter) links() {
	_ = ast.Walk(l.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			l.checkDestination(n, string(n.Destination), false)
		case *ast.Image:
			if strings.TrimSpace(plainText(n, l.src)) == "" {
				l.add("imagen-sin-alt", sevInfo, l.pos(n),
					"Imagen sin texto alternativo: quien usa lector de pantalla no sabe qué muestra", nil)
			}
			l.checkDestination(n, string(n.Destination), true)
		}
		return ast.WalkContinue, nil
	})
}

func (l *linter) checkDestination(n ast.Node, dest string, image bool) {
	switch {
	case dest == "" || dest == "#":
		return
	case strings.HasPrefix(dest, "#"):
		if !image {
			l.checkAnchor(n, dest)
		}
	case hasScheme.MatchString(dest) || strings.HasPrefix(dest, "//"):
		return // externo (http, mailto…): no se revisa sin red
	default:
		l.checkLocalFile(n, dest)
	}
}

func (l *linter) checkAnchor(n ast.Node, dest string) {
	frag := dest[1:]
	if dec, err := url.PathUnescape(frag); err == nil {
		frag = dec
	}
	if l.anchors[strings.ToLower(frag)] {
		return
	}
	pos := l.pos(n)
	best := l.closestAnchor(strings.ToLower(frag))
	if best == "" {
		l.add("ancla-rota", sevError, pos, fmt.Sprintf("El enlace apunta a %s, pero no hay ningún título con esa ancla", dest), nil)
		return
	}
	var fix *Fix
	if from, ok := l.findDestination(pos, dest); ok {
		fix = &Fix{
			Label: "Cambiar a #" + best,
			Edits: []Edit{{From: from, To: from + len(dest), Insert: "#" + best}},
		}
	}
	l.add("ancla-rota", sevError, pos,
		fmt.Sprintf("El enlace apunta a %s, que no existe. ¿Quisiste decir #%s?", dest, best), fix)
}

// findDestination busca "](dest" a partir de pos, en la misma zona del texto.
func (l *linter) findDestination(pos int, dest string) (int, bool) {
	window := l.src[pos:min(len(l.src), pos+4000)]
	if i := bytes.Index(window, []byte("]("+dest)); i >= 0 {
		return pos + i + 2, true
	}
	return 0, false
}

// closestAnchor sugiere el ancla existente más parecida, si hay una cercana.
func (l *linter) closestAnchor(target string) string {
	best, bestD := "", -1
	for _, h := range l.headings {
		id := strings.ToLower(h.id)
		if id == "" {
			continue
		}
		d := levenshtein(target, id)
		if bestD < 0 || d < bestD {
			best, bestD = h.id, d
		}
	}
	limit := max(2, len([]rune(target))/3)
	if bestD < 0 || bestD > limit {
		return ""
	}
	return best
}

func (l *linter) checkLocalFile(n ast.Node, dest string) {
	if l.repo == "" {
		return
	}
	path := dest
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	if dec, err := url.PathUnescape(path); err == nil {
		path = dec
	}
	if path == "" {
		return
	}
	full := filepath.Join(l.repo, filepath.FromSlash(strings.TrimLeft(path, "/")))
	if !within(l.repo, full) {
		return // ../../issues y similares: rutas de la web de GitHub, no archivos
	}
	if _, err := os.Stat(full); err == nil {
		return
	}
	l.add("archivo-inexistente", sevError, l.pos(n), fmt.Sprintf("%s no existe en el repo", path), nil)
}

// ---- Regla: bloques de código sin lenguaje ----

func (l *linter) codeWithoutLanguage() {
	_ = ast.Walk(l.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		c, ok := n.(*ast.FencedCodeBlock)
		if !ok || !entering || c.Info != nil || c.Lines().Len() == 0 {
			return ast.WalkContinue, nil
		}
		first := c.Lines().At(0)
		fenceEnd := first.Start - 1 // el \n de la línea de apertura
		if fenceEnd < 0 {
			return ast.WalkContinue, nil
		}
		var fix *Fix
		if bytes.HasPrefix(bytes.TrimLeft(first.Value(l.src), " "), []byte("$ ")) {
			fix = &Fix{Label: "Marcar como console", Edits: []Edit{{From: fenceEnd, To: fenceEnd, Insert: "console"}}}
		}
		l.add("codigo-sin-lenguaje", sevInfo, l.lineStart(fenceEnd),
			"Bloque de código sin lenguaje: GitHub no lo resalta", fix)
		return ast.WalkContinue, nil
	})
}

// ---- Regla: <img> sin alt en HTML crudo ----

var (
	htmlImg = regexp.MustCompile(`(?is)<img\b[^>]*>`)
	htmlAlt = regexp.MustCompile(`(?i)\balt\s*=`)
)

func (l *linter) htmlImagesWithoutAlt() {
	_ = ast.Walk(l.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if _, ok := n.(*ast.HTMLBlock); !ok {
			if _, ok := n.(*ast.RawHTML); !ok {
				return ast.WalkContinue, nil
			}
		}
		raw, start := l.rawHTML(n), l.rawHTMLStart(n)
		for _, m := range htmlImg.FindAllIndex(raw, -1) {
			if !htmlAlt.Match(raw[m[0]:m[1]]) {
				l.add("imagen-sin-alt", sevInfo, start+m[0],
					"Imagen sin texto alternativo: quien usa lector de pantalla no sabe qué muestra", nil)
			}
		}
		return ast.WalkContinue, nil
	})
}

// ---- Regla: tabla de contenido desactualizada ----

var tocTitle = regexp.MustCompile(`(?i)^(contenidos?|[íi]ndice|tabla de contenidos?|contents|table of contents|toc)$`)

type tocEntry struct {
	level int
	id    string
}

func (l *linter) tableOfContents() {
	var list *ast.List
	_ = ast.Walk(l.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if list != nil {
			return ast.WalkStop, nil
		}
		if ls, ok := n.(*ast.List); ok && entering {
			if _, nested := ls.Parent().(*ast.ListItem); !nested && l.looksLikeTOC(ls) {
				list = ls
			}
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	if list == nil {
		return
	}

	var actual []tocEntry
	depth := l.tocEntries(list, 1, &actual)

	// El título de la propia tabla no va en ella.
	var own *ast.Heading
	if h, ok := list.PreviousSibling().(*ast.Heading); ok {
		own = h
	}
	var expected []heading
	for _, h := range l.headings {
		if h.level < 2 || h.level > 1+depth || h.node == own || h.id == "" {
			continue
		}
		expected = append(expected, h)
	}

	same := len(actual) == len(expected)
	for i := 0; same && i < len(actual); i++ {
		same = actual[i].id == strings.ToLower(expected[i].id)
	}
	if same || len(expected) == 0 {
		return
	}

	start, end := l.blockRange(list)
	l.add("toc-desactualizada", sevWarning, start, "La tabla de contenido no coincide con los títulos", &Fix{
		Label: "Regenerar",
		Edits: []Edit{{From: start, To: end, Insert: renderTOC(expected, list)}},
	})
}

// looksLikeTOC: una lista donde cada ítem es solo un enlace a #ancla, bajo un
// título tipo "Contenido" o antes del primer título de nivel 2.
func (l *linter) looksLikeTOC(ls *ast.List) bool {
	if !onlyAnchorLinks(ls) {
		return false
	}
	if h, ok := ls.PreviousSibling().(*ast.Heading); ok && tocTitle.MatchString(strings.TrimSpace(plainText(h, l.src))) {
		return true
	}
	if ls.ChildCount() < 3 {
		return false
	}
	start, _ := l.blockRange(ls)
	for _, h := range l.headings {
		if h.level == 2 {
			return start < h.pos
		}
	}
	return false
}

func onlyAnchorLinks(ls *ast.List) bool {
	if ls.ChildCount() == 0 {
		return false
	}
	for item := ls.FirstChild(); item != nil; item = item.NextSibling() {
		ok := false
		for c := item.FirstChild(); c != nil; c = c.NextSibling() {
			switch c := c.(type) {
			case *ast.TextBlock, *ast.Paragraph:
				link, isLink := c.FirstChild().(*ast.Link)
				ok = isLink && c.ChildCount() == 1 && strings.HasPrefix(string(link.Destination), "#")
			case *ast.List:
				if !onlyAnchorLinks(c) {
					return false
				}
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// tocEntries aplana la lista y devuelve su profundidad máxima.
func (l *linter) tocEntries(ls *ast.List, level int, out *[]tocEntry) int {
	depth := level
	for item := ls.FirstChild(); item != nil; item = item.NextSibling() {
		for c := item.FirstChild(); c != nil; c = c.NextSibling() {
			if sub, ok := c.(*ast.List); ok {
				depth = max(depth, l.tocEntries(sub, level+1, out))
				continue
			}
			if link, ok := c.FirstChild().(*ast.Link); ok {
				id := string(link.Destination)[1:]
				if dec, err := url.PathUnescape(id); err == nil {
					id = dec
				}
				*out = append(*out, tocEntry{level: level, id: strings.ToLower(id)})
			}
		}
	}
	return depth
}

// renderTOC escribe la lista con el mismo estilo que la original: el mismo
// marcador (-, *, +) o números correlativos si era numerada. Cada sublista se
// sangra hasta el texto de su ítem padre, como pide Markdown.
func renderTOC(hs []heading, ls *ast.List) string {
	esc := strings.NewReplacer("[", `\[`, "]", `\]`)
	var b strings.Builder
	var counts []int        // número actual por nivel (listas numeradas)
	indents := []string{""} // sangría de cada nivel
	for i, h := range hs {
		depth := h.level - 2
		for len(indents) <= depth {
			indents = append(indents, indents[len(indents)-1]+"   ")
		}
		for len(counts) <= depth {
			counts = append(counts, 0)
		}
		counts = counts[:depth+1]
		counts[depth]++
		marker := string(ls.Marker) + " "
		if ls.IsOrdered() {
			marker = fmt.Sprintf("%d%c ", counts[depth], ls.Marker)
		}
		// La sangría del nivel siguiente es hasta el texto de este ítem.
		indents = append(indents[:depth+1], indents[depth]+strings.Repeat(" ", len(marker)))
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%s%s[%s](#%s)", indents[depth], marker, esc.Replace(strings.TrimSpace(h.text)), h.id)
	}
	return b.String()
}

// blockRange va del inicio de la primera línea al final de la última línea de
// un bloque (sin el \n final).
func (l *linter) blockRange(n ast.Node) (start, end int) {
	start, last := -1, -1
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if c.Type() == ast.TypeBlock && c.Lines() != nil {
			for i := 0; i < c.Lines().Len(); i++ {
				s := c.Lines().At(i)
				if start < 0 || s.Start < start {
					start = s.Start
				}
				last = max(last, s.Stop-1)
			}
		}
		return ast.WalkContinue, nil
	})
	if start < 0 {
		return 0, 0
	}
	return l.lineStart(start), l.lineEnd(max(last, start))
}

// ---- Regla: espacios al final de línea ----

func (l *linter) trailingSpaces() {
	code := map[int]bool{} // líneas dentro de bloques de código
	_ = ast.Walk(l.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		switch n.(type) {
		case *ast.FencedCodeBlock, *ast.CodeBlock, *ast.HTMLBlock:
			if entering {
				for i := 0; i < n.Lines().Len(); i++ {
					code[l.line(n.Lines().At(i).Start)] = true
				}
			}
		}
		return ast.WalkContinue, nil
	})
	for i, start := range l.lineStarts {
		end := l.lineEnd(start)
		line := l.src[start:end]
		trimmed := bytes.TrimRight(line, " \t")
		if len(trimmed) == len(line) || code[i+1] {
			continue
		}
		ws := line[len(trimmed):]
		// Dos o más espacios después de texto son un salto de línea forzado.
		if len(trimmed) > 0 && len(ws) >= 2 && !bytes.ContainsRune(ws, '\t') {
			continue
		}
		msg := "Espacios al final de la línea"
		if len(trimmed) == 0 {
			msg = "Línea vacía con espacios"
		}
		l.add("espacios-finales", sevInfo, start, msg, &Fix{
			Label: "Quitar",
			Edits: []Edit{{From: start + len(trimmed), To: end}},
		})
	}
}

// ---- Regla: salto de línea al final del archivo ----

func (l *linter) finalNewline() {
	if n := len(l.src); n > 0 && l.src[n-1] != '\n' {
		l.add("salto-final", sevInfo, n-1, "El archivo no termina con un salto de línea", &Fix{
			Label: "Agregar",
			Edits: []Edit{{From: n, To: n, Insert: "\n"}},
		})
	}
}

// ---- Resumen por repo (para los tiles) ----

type summary struct {
	modified int64
	issues   int
	worst    string
}

var (
	summaryMu    sync.Mutex
	summaryCache = map[string]summary{}
)

// lintSummary cuenta los problemas del README de un repo. Se guarda por fecha
// de modificación: la revisión cada 3 s no vuelve a leer lo que no cambió.
func lintSummary(r Repo) (int, string) {
	summaryMu.Lock()
	c, ok := summaryCache[r.Readme]
	summaryMu.Unlock()
	if ok && c.modified == r.Modified {
		return c.issues, c.worst
	}
	text, _, err := readForEdit(r.Readme)
	if err != nil {
		return 0, ""
	}
	issues := lintMarkdown([]byte(text), r.Path)
	c = summary{modified: r.Modified, issues: len(issues), worst: worstSeverity(issues)}
	summaryMu.Lock()
	summaryCache[r.Readme] = c
	summaryMu.Unlock()
	return c.issues, c.worst
}

func worstSeverity(issues []Issue) string {
	rank := map[string]int{sevInfo: 1, sevWarning: 2, sevError: 3}
	worst := ""
	for _, is := range issues {
		if rank[is.Severity] > rank[worst] {
			worst = is.Severity
		}
	}
	return worst
}

// ---- Utilidades ----

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

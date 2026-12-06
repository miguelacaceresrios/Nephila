package main

import (
	"sort"

	"github.com/yuin/goldmark/ast"
	"strings"
	"testing"
)

func issuesOf(t *testing.T, src string, rule string) []Issue {
	t.Helper()
	var out []Issue
	for _, is := range lintMarkdown([]byte(src), "") {
		if is.Rule == rule {
			out = append(out, is)
		}
	}
	return out
}

// applyFix aplica las ediciones de un arreglo (de atrás hacia adelante).
func applyFix(src string, f *Fix) string {
	edits := append([]Edit{}, f.Edits...)
	sort.Slice(edits, func(i, j int) bool { return edits[i].From > edits[j].From })
	for _, e := range edits {
		src = src[:e.From] + e.Insert + src[e.To:]
	}
	return src
}

func TestTitulosSaltos(t *testing.T) {
	src := "# Uno\n\n### Tres\n\n## Dos\n\nTítulo\n------\n\n#### Cuatro\n"
	is := issuesOf(t, src, "titulos-saltos")
	if len(is) != 2 {
		t.Fatalf("issues = %+v", is)
	}
	if is[0].Line != 3 || is[1].Line != 10 {
		t.Errorf("líneas = %d, %d", is[0].Line, is[1].Line)
	}
	if got := applyFix(src, is[0].Fix); !strings.Contains(got, "\n## Tres\n") {
		t.Errorf("arreglo:\n%s", got)
	}
}

func TestAnclaRota(t *testing.T) {
	src := "# Proyecto\n\nVer [instalación](#instalacion), [uso](#uso), [x](#nada-que-ver) y <a name=\"html\"></a>[h](#html).\n\n## Instalación\n\n## Uso\n"
	is := issuesOf(t, src, "ancla-rota")
	if len(is) != 2 {
		t.Fatalf("issues = %+v", is)
	}
	if is[0].Fix == nil || is[0].Fix.Label != "Cambiar a #instalación" {
		t.Fatalf("arreglo = %+v", is[0].Fix)
	}
	if got := applyFix(src, is[0].Fix); !strings.Contains(got, "[instalación](#instalación)") {
		t.Errorf("arreglo:\n%s", got)
	}
	if is[1].Fix != nil {
		t.Errorf("#nada-que-ver no debería tener sugerencia: %+v", is[1].Fix)
	}
}

func TestArchivoInexistente(t *testing.T) {
	repo := t.TempDir()
	mkdirs(t, repo, "docs")
	touch(t, repo, "docs/ok.png")
	src := "![ok](docs/ok.png) ![no](docs/no.png) [lic](LICENSE) [rel](../../releases) [web](https://x.dev) [q](docs/ok.png?raw=true)\n"
	var got []string
	for _, is := range lintMarkdown([]byte(src), repo) {
		if is.Rule == "archivo-inexistente" {
			got = append(got, is.Message)
		}
	}
	want := []string{"docs/no.png no existe en el repo", "LICENSE no existe en el repo"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, quería %q", got, want)
	}
}

func TestCodigoSinLenguaje(t *testing.T) {
	src := "```\n$ go run .\n```\n\n```go\nx\n```\n\n```\nplano\n```\n"
	is := issuesOf(t, src, "codigo-sin-lenguaje")
	if len(is) != 2 || is[0].Line != 1 || is[1].Line != 9 {
		t.Fatalf("issues = %+v", is)
	}
	if got := applyFix(src, is[0].Fix); !strings.HasPrefix(got, "```console\n$ go run .") {
		t.Errorf("arreglo:\n%s", got)
	}
	if is[1].Fix != nil {
		t.Error("sin pista no debería sugerir lenguaje")
	}
}

func TestImagenSinAlt(t *testing.T) {
	src := "![](a.png) ![bien](b.png)\n\n<p align=\"center\"><img src=\"c.png\" width=\"80\"></p>\n\n<img src=\"d.png\" alt=\"d\">\n"
	if is := issuesOf(t, src, "imagen-sin-alt"); len(is) != 2 || is[0].Line != 1 || is[1].Line != 3 {
		t.Fatalf("issues = %+v", is)
	}
}

func TestTOC(t *testing.T) {
	src := `# Proyecto

## Contenido

- [Instalación](#instalación)
- [Viejo](#viejo)

## Instalación

### Detalle

## Uso

## Licencia
`
	is := issuesOf(t, src, "toc-desactualizada")
	if len(is) != 1 || is[0].Line != 5 {
		t.Fatalf("issues = %+v", is)
	}
	got := applyFix(src, is[0].Fix)
	want := "- [Instalación](#instalación)\n- [Uso](#uso)\n- [Licencia](#licencia)\n\n## Instalación"
	if !strings.Contains(got, want) {
		t.Errorf("arreglo:\n%s", got)
	}
	if again := issuesOf(t, got, "toc-desactualizada"); len(again) != 0 {
		t.Errorf("después de regenerar sigue el problema: %+v", again)
	}
}

func TestTOCAnidada(t *testing.T) {
	src := "## Índice\n\n* [A](#a)\n  * [Viejo](#viejo)\n\n## A\n\n### A1\n\n#### Muy hondo\n\n## B\n"
	is := issuesOf(t, src, "toc-desactualizada")
	if len(is) != 1 {
		t.Fatalf("issues = %+v", is)
	}
	got := applyFix(src, is[0].Fix)
	if !strings.Contains(got, "* [A](#a)\n  * [A1](#a1)\n* [B](#b)\n") {
		t.Errorf("arreglo:\n%s", got)
	}
}

func TestTOCNumerada(t *testing.T) {
	src := "## Contenido\n\n1. [A](#a)\n\n## A\n\n### A1\n\n## B\n"
	is := issuesOf(t, src, "toc-desactualizada")
	if len(is) != 1 {
		t.Fatalf("issues = %+v", is)
	}
	// Sin sublistas en la original, solo nivel 2.
	got := applyFix(src, is[0].Fix)
	if !strings.Contains(got, "1. [A](#a)\n2. [B](#b)\n") {
		t.Errorf("arreglo:\n%s", got)
	}

	hs := []heading{{level: 2, text: "Uno", id: "uno"}, {level: 3, text: "Sub", id: "sub"}, {level: 2, text: "Dos", id: "dos"}}
	for i := 3; i <= 10; i++ {
		hs = append(hs, heading{level: 2, text: "X", id: "x"})
	}
	hs = append(hs, heading{level: 3, text: "Hondo", id: "hondo"})
	out := renderTOC(hs, &ast.List{Marker: '.', Start: 1})
	for _, want := range []string{"1. [Uno](#uno)\n   1. [Sub](#sub)\n2. [Dos](#dos)", "10. [X](#x)\n    1. [Hondo](#hondo)"} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q en:\n%s", want, out)
		}
	}
}

// Una lista de enlaces a anclas que no es una tabla de contenido no se toca.
func TestNoEsTOC(t *testing.T) {
	src := "# P\n\n## Uso\n\nOpciones:\n\n- [a](#uso)\n- [b](#uso)\n- [c](#uso)\n\n## Otra\n"
	if is := issuesOf(t, src, "toc-desactualizada"); len(is) != 0 {
		t.Errorf("issues = %+v", is)
	}
}

func TestEspaciosFinales(t *testing.T) {
	src := "Hola \nsalto forzado  \n   \ntab\t\n```\ncódigo   \n```\n"
	is := issuesOf(t, src, "espacios-finales")
	if len(is) != 3 {
		t.Fatalf("issues = %+v", is)
	}
	got := src
	for i := len(is) - 1; i >= 0; i-- {
		got = applyFix(got, is[i].Fix)
	}
	if got != "Hola\nsalto forzado  \n\ntab\n```\ncódigo   \n```\n" {
		t.Errorf("arreglado = %q", got)
	}
}

func TestSaltoFinal(t *testing.T) {
	is := issuesOf(t, "# x", "salto-final")
	if len(is) != 1 || applyFix("# x", is[0].Fix) != "# x\n" {
		t.Fatalf("issues = %+v", is)
	}
	if len(issuesOf(t, "# x\n", "salto-final")) != 0 {
		t.Error("con salto final no debería haber problema")
	}
}

// Las plantillas de serie no deberían traer problemas propios.
func TestPlantillasLimpias(t *testing.T) {
	ts, err := builtinTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, tpl := range ts {
		for _, is := range lintMarkdown([]byte(tpl.Body), "") {
			if is.Severity != sevInfo {
				t.Errorf("%s/%s línea %d: %s", tpl.Lang, tpl.Name, is.Line, is.Message)
			}
		}
	}
}

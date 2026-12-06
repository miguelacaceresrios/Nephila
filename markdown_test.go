package main

import (
	"strings"
	"testing"
)

func TestGithubSlug(t *testing.T) {
	casos := map[string]string{
		"Por qué":          "por-qué",
		"Hello, World!":    "hello-world",
		"C++ & Go":         "c--go",
		"snake_case-ok":    "snake_case-ok",
		"Versión 2.0":      "versión-20",
		"Emoji 🚀 al final": "emoji--al-final",
	}
	for in, want := range casos {
		if got := githubSlug(in); got != want {
			t.Errorf("githubSlug(%q) = %q, quería %q", in, got, want)
		}
	}
}

func render(t *testing.T, src string) string {
	t.Helper()
	out, err := renderMarkdown([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func assertContains(t *testing.T, html string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(html, w) {
			t.Errorf("falta %q en:\n%s", w, html)
		}
	}
}

func assertNotContains(t *testing.T, html string, bad ...string) {
	t.Helper()
	for _, b := range bad {
		if strings.Contains(html, b) {
			t.Errorf("no debería estar %q en:\n%s", b, html)
		}
	}
}

func TestRenderAnclasRepetidas(t *testing.T) {
	out := render(t, "## Uso\n\n## Uso\n\n## Uso\n")
	assertContains(t, out, `id="uso"`, `id="uso-1"`, `id="uso-2"`)
}

func TestRenderGFM(t *testing.T) {
	out := render(t, "| a | b |\n|---|---|\n| 1 | 2 |\n\n- [x] hecho\n- [ ] falta\n\n~~viejo~~ :rocket:\n\nTexto[^1].\n\n[^1]: Nota.\n")
	assertContains(t, out, "<table>", `type="checkbox"`, "checked", "<del>viejo</del>", "🚀", "footnote")
}

func TestRenderAlertas(t *testing.T) {
	out := render(t, "> [!WARNING]\n> Cuidado con esto.\n\n> [!note]\n>\n> Párrafo aparte.\n\n> Cita normal\n")
	assertContains(t, out,
		`<div class="markdown-alert markdown-alert-warning">`,
		`<p class="markdown-alert-title">Warning</p>`,
		"Cuidado con esto.",
		`markdown-alert-note`,
		"Párrafo aparte.",
		"<blockquote>",
	)
	assertNotContains(t, out, "[!WARNING]", "[!note]")
}

func TestRenderResaltado(t *testing.T) {
	out := render(t, "```go\nfunc main() {}\n```\n")
	assertContains(t, out, `class="chroma"`)
}

// El HTML crudo útil pasa; lo peligroso no.
func TestRenderSanitiza(t *testing.T) {
	out := render(t, `<p align="center"><img src="logo.png" width="120" alt="logo"></p>

<script>alert(1)</script>

<img src="x.png" onerror="alert(1)">

<a href="javascript:alert(1)">mal</a>

<iframe src="https://example.com"></iframe>

<details><summary>Más</summary>oculto</details>
`)
	assertContains(t, out, `align="center"`, `width="120"`, `src="logo.png"`, "<details>", "<summary>")
	assertNotContains(t, out, "<script", "onerror", "javascript:", "<iframe")
}

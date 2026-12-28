package main

import (
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func repoDePrueba(t *testing.T, files map[string]string) Repo {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "carpeta")
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	os.MkdirAll(dir, 0o755)
	return Repo{Name: "carpeta", Path: dir}
}

const gitConfig = "[remote \"origin\"]\n\turl = https://github.com/ana/tienda.git\n"

func TestDatosDelRepo(t *testing.T) {
	f := readFacts(repoDePrueba(t, map[string]string{
		".git/config":                 gitConfig,
		"LICENSE":                     "MIT License\n\nCopyright (c) 2026 Ana Ruiz\n",
		".github/workflows/ci.yml":    "",
		".github/workflows/abc.yml":   "",
		"package.json":                `{"description": "Vende cosas"}`,
		"src/Tienda.Api/Api.csproj":   `<Project Sdk="Microsoft.NET.Sdk.Web" />`,
		"tests/Tienda.Tests/a.csproj": "",
	}))
	got := []string{f.Name, f.Owner, f.License, f.Author, f.CI, f.Description, f.Kind}
	want := []string{"tienda", "ana", "MIT", "Ana Ruiz", "ci.yml", "Vende cosas", "web"}
	if !slices.Equal(got, want) {
		t.Fatalf("quería %q, salió %q", want, got)
	}
}

func TestPlantillaSugerida(t *testing.T) {
	for kind, files := range map[string]map[string]string{
		"bot":        {"requirements.txt": "discord.py==2.4"},
		"juego":      {"project.godot": ""},
		"extension":  {"package.json": `{"engines": {"vscode": "^1.90.0"}}`},
		"escritorio": {"App.csproj": "<UseWPF>true</UseWPF>"},
		"cli":        {"main.go": "", "go.mod": "module x"},
		"libreria":   {"go.mod": "module x"},
		"esencial":   {},
		"perfil":     {".git/config": "url = git@github.com:ana/ana.git\n"},
	} {
		if got := readFacts(repoDePrueba(t, files)).Kind; got != kind {
			t.Errorf("quería %s, salió %s", kind, got)
		}
	}
}

// Ningún bloque ni plantilla puede dejar una marca sin completar.
func TestNoQuedanMarcas(t *testing.T) {
	f := facts{Name: "x", Has: map[string]bool{}}
	templates, err := builtinTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, tpl := range templates {
		if strings.Contains(f.fill(tpl.Body, tpl.Lang), "{{") {
			t.Errorf("%s/%s deja marcas", tpl.Lang, tpl.Name)
		}
	}
	for _, lang := range []string{"es", "en"} {
		blocks, err := blocksFor(lang, f)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range blocks {
			if strings.Contains(b.Body, "{{") {
				t.Errorf("bloque %s/%s deja marcas", lang, b.ID)
			}
		}
	}
}

func TestIdeas(t *testing.T) {
	ids := func(f facts, md string) []string {
		out := []string{}
		for _, i := range ideasFor(f, md) {
			out = append(out, i.ID)
		}
		return out
	}
	f := facts{Name: "x", Kind: "web", Has: map[string]bool{"ci": true, "docker": true, "tests": true, "license": true}}

	pobre := ids(f, "# x\n")
	for _, want := range []string{"descripcion", "captura", "insignia-ci", "docker", "pruebas", "licencia", "decisiones"} {
		if !slices.Contains(pobre, want) {
			t.Errorf("falta la idea %s en %v", want, pobre)
		}
	}

	completo := "# x\n[![CI](https://github.com/a/x/actions/workflows/ci.yml/badge.svg)](x)\n\nVende entradas para eventos deportivos en la región.\n\n![Pantalla](docs/a.png)\n\nUsa Docker.\n\n## Decisiones\n\n## Pruebas\n\n## Licencia\n"
	if got := ids(f, completo); len(got) > 0 {
		t.Errorf("un README completo no debería tener ideas: %v", got)
	}
	// Lo que está en un comentario o en un bloque de código no cuenta.
	if got := ids(f, "# x\n<!-- ![a](docs/a.png) -->\n```md\n## Licencia\n```\n"); !slices.Contains(got, "captura") || !slices.Contains(got, "licencia") {
		t.Errorf("contó algo que no se ve: %v", got)
	}
}

// Cada bloque que propone una idea existe.
func TestLasIdeasApuntanABloquesReales(t *testing.T) {
	blocks, _ := blocksFor("es", facts{})
	f := facts{Kind: "web", Has: map[string]bool{"ci": true, "docker": true, "tests": true, "license": true, "env": true}}
	for _, i := range ideasFor(f, "") {
		if i.Block != "" && !slices.ContainsFunc(blocks, func(b Block) bool { return b.ID == i.Block }) {
			t.Errorf("la idea %s usa el bloque %s, que no existe", i.ID, i.Block)
		}
	}
}

func TestBannerBienFormado(t *testing.T) {
	for _, style := range []string{"ondas", "bloques", "terminal"} {
		svg, err := Banner{Title: `<script>"Ñandú" & cía</script>`, Subtitle: "a < b", Style: style, Color: "#0B4F6C"}.svg()
		if err != nil {
			t.Fatal(err)
		}
		d := xml.NewDecoder(strings.NewReader(svg))
		for {
			tok, err := d.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("%s: %v", style, err)
			}
			if el, ok := tok.(xml.StartElement); ok && el.Name.Local == "script" {
				t.Fatalf("%s: se coló un script", style)
			}
		}
	}
	for _, b := range []Banner{{Style: "ondas", Color: "#000000"}, {Title: "x", Style: "otro", Color: "#000000"}, {Title: "x", Style: "ondas", Color: `red" onload="x`}} {
		if _, err := b.svg(); err == nil {
			t.Errorf("debería rechazarse: %+v", b)
		}
	}
}

func TestElBannerNoPisaUnArchivoAjeno(t *testing.T) {
	b := Banner{Title: "x", Style: "ondas", Color: "#000000"}
	repo := repoDePrueba(t, nil)
	for range 2 { // la segunda vez reemplaza el suyo
		if _, err := saveBanner(repo, b); err != nil {
			t.Fatal(err)
		}
	}
	ajeno := repoDePrueba(t, map[string]string{bannerFile: "<svg>mío</svg>"})
	if _, err := saveBanner(ajeno, b); err == nil {
		t.Fatal("pisó un banner hecho a mano")
	}
}

func TestCrearReadmeNoPisaUnoQueAparecio(t *testing.T) {
	repo := repoDePrueba(t, nil)
	if _, _, err := createReadme(repo.Path, "# uno\n"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := createReadme(repo.Path, "# dos\n"); err != errConflict {
		t.Fatalf("quería un conflicto, salió %v", err)
	}
	if got := readSmall(filepath.Join(repo.Path, "README.md")); got != "# uno\n" {
		t.Fatalf("cambió: %q", got)
	}
}

func TestPlantillaPropiaIdaYVuelta(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	f := facts{Name: "tienda", Owner: "ana"}
	if _, err := saveOwnTemplate("Mi estilo", "es", "# tienda\n\nVer github.com/ana/tienda\n", f); err != nil {
		t.Fatal(err)
	}
	if _, err := saveOwnTemplate("Mi estilo", "es", "# otra\n", f); err == nil {
		t.Fatal("se pisó la plantilla")
	}
	os.WriteFile(filepath.Join(home, ".nephila", "templates", "es", "rota.md"), []byte("sin frontmatter"), 0o644)

	own := ownTemplates()
	if len(own) != 1 || own[0].Title != "Mi estilo" || !own[0].Own {
		t.Fatalf("%+v", own)
	}
	otro := facts{Name: "blog", Owner: "luis"}
	if got := otro.fill(own[0].Body, "es"); got != "# blog\n\nVer github.com/luis/blog\n" {
		t.Fatalf("%q", got)
	}
}

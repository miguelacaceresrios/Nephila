package main

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Las plantillas de serie van embebidas: templates/<idioma>/<nombre>.md.
// Las del usuario (~/.nephila/templates/) se cargarán después.
//
//go:embed templates
var builtinFS embed.FS

type Template struct {
	Name        string   `json:"name" yaml:"name"` // identificador, igual en todos los idiomas
	Lang        string   `json:"lang" yaml:"-"`
	Title       string   `json:"title" yaml:"title"`
	Description string   `json:"description" yaml:"description"`
	Sections    []string `json:"sections" yaml:"sections"`
	Body        string   `json:"body" yaml:"-"`
}

// parseTemplate separa el frontmatter (entre dos líneas "---") del cuerpo.
func parseTemplate(src []byte) (Template, error) {
	var t Template
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	rest, ok := bytes.CutPrefix(src, []byte("---\n"))
	if !ok {
		return t, fmt.Errorf("falta el frontmatter")
	}
	front, body, ok := bytes.Cut(rest, []byte("\n---\n"))
	if !ok {
		return t, fmt.Errorf("el frontmatter no se cierra")
	}
	if err := yaml.Unmarshal(front, &t); err != nil {
		return t, err
	}
	if t.Name == "" || t.Title == "" {
		return t, fmt.Errorf("faltan name o title")
	}
	t.Body = strings.TrimLeft(string(body), "\n")
	return t, nil
}

// builtinTemplates devuelve el catálogo de serie, ordenado por nombre e idioma.
func builtinTemplates() ([]Template, error) {
	var out []Template
	err := fs.WalkDir(builtinFS, "templates", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".md" {
			return err
		}
		src, err := builtinFS.ReadFile(p)
		if err != nil {
			return err
		}
		t, err := parseTemplate(src)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		if want := strings.TrimSuffix(path.Base(p), ".md"); t.Name != want {
			return fmt.Errorf("%s: name %q no coincide con el archivo", p, t.Name)
		}
		t.Lang = path.Base(path.Dir(p))
		out = append(out, t)
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Lang < out[j].Lang
	})
	return out, err
}

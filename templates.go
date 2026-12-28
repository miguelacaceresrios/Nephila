package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Las plantillas de serie van embebidas: templates/<idioma>/<nombre>.md.
// Las del usuario viven en ~/.nephila/templates/<idioma>/ con el mismo formato.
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
	Own         bool     `json:"own" yaml:"-"` // la guardó el usuario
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

// ownTemplates lee las plantillas del usuario. Una mal escrita se salta: no
// puede dejar sin catálogo a las demás.
func ownTemplates() []Template {
	dir, err := configDir()
	if err != nil {
		return nil
	}
	var out []Template
	for _, lang := range []string{"es", "en"} {
		files, _ := filepath.Glob(filepath.Join(dir, "templates", lang, "*.md"))
		for _, file := range files {
			t, err := parseTemplate([]byte(readSmall(file)))
			if err != nil {
				continue
			}
			t.Name, t.Lang, t.Own = strings.TrimSuffix(filepath.Base(file), ".md"), lang, true
			out = append(out, t)
		}
	}
	return out
}

var errTemplateFields = errors.New("la plantilla necesita un nombre y contenido")

// saveOwnTemplate guarda un README como plantilla. Los datos del repo del que
// sale se cambian por marcas, para que sirva en otro.
func saveOwnTemplate(title, lang, body string, f facts) (Template, error) {
	title = strings.TrimSpace(title)
	name := githubSlug(title)
	if name == "" || strings.TrimSpace(body) == "" || (lang != "es" && lang != "en") {
		return Template{}, errTemplateFields
	}
	if f.Owner != "" {
		body = strings.ReplaceAll(body, "github.com/"+f.Owner+"/"+f.Name, "github.com/{{repo.owner}}/{{repo.name}}")
	}
	body = strings.Replace(body, "# "+f.Name+"\n", "# {{repo.name}}\n", 1)

	t := Template{Name: name, Lang: lang, Title: title, Description: "Guardada desde " + f.Name + ".", Body: body, Own: true}
	front, err := yaml.Marshal(t)
	if err != nil {
		return t, err
	}
	dir, err := configDir()
	if err != nil {
		return t, err
	}
	dir = filepath.Join(dir, "templates", lang)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return t, err
	}
	// Sin reemplazar: dos plantillas con el mismo nombre no se pisan.
	file, err := os.OpenFile(filepath.Join(dir, name+".md"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return t, fmt.Errorf("ya tienes una plantilla llamada %q", title)
	}
	if err != nil {
		return t, err
	}
	_, err = fmt.Fprintf(file, "---\n%s---\n%s", front, body)
	return t, errors.Join(err, file.Close())
}

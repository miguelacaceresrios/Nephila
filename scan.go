package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Repo es un repositorio encontrado al escanear. Si tiene README.md es un
// canal de la cuadrícula; si no, aparece en "Sin README".
type Repo struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Readme   string `json:"readme,omitempty"`   // ruta del README.md; vacía si no tiene
	Modified int64  `json:"modified,omitempty"` // última modificación del README (ms Unix)
	Issues   int    `json:"issues"`             // problemas que encontró la revisión
	Worst    string `json:"worst,omitempty"`    // la severidad más alta entre ellos
}

// readmeOf completa Readme y Modified leyendo la raíz del repo.
func readmeOf(r Repo, entries []os.DirEntry) Repo {
	r.Readme, r.Modified = "", 0
	if path := findReadme(r.Path, entries); path != "" {
		r.Readme = path
		if fi, err := os.Stat(path); err == nil {
			r.Modified = fi.ModTime().UnixMilli()
		}
		r.Issues, r.Worst = lintSummary(r)
	}
	return r
}

// refreshRepo vuelve a mirar solo el README de un repo ya conocido: si se
// creó, se borró o cambió. Es barato; sirve para revisar seguido sin escanear.
func refreshRepo(r Repo) Repo {
	entries, err := os.ReadDir(r.Path)
	if err != nil {
		return readmeOf(r, nil)
	}
	return readmeOf(r, entries)
}

// scanDepth es cuántas carpetas por debajo de cada raíz se busca.
const scanDepth = 3

// Carpetas que nunca contienen repos propios y que pueden ser enormes.
var skipDirs = map[string]bool{
	"node_modules": true,
	"vendor":       true,
	"target":       true,
	"dist":         true,
	"build":        true,
}

// scanRoots busca repos (carpetas con .git) bajo cada raíz. No entra dentro de
// un repo ya encontrado, ni a carpetas ocultas, ni sigue enlaces simbólicos.
func scanRoots(roots []string) []Repo {
	seen := map[string]bool{}
	var out []Repo
	for _, root := range roots {
		scanDir(root, 0, seen, &out)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func scanDir(dir string, depth int, seen map[string]bool, out *[]Repo) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	if hasEntry(entries, ".git") { // .git puede ser carpeta o archivo (worktrees, submódulos)
		abs, err := filepath.Abs(dir)
		if err != nil || seen[abs] {
			return
		}
		seen[abs] = true
		*out = append(*out, readmeOf(Repo{Name: filepath.Base(abs), Path: abs}, entries))
		return
	}
	if depth >= scanDepth {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") || skipDirs[name] {
			continue
		}
		scanDir(filepath.Join(dir, name), depth+1, seen, out)
	}
}

func hasEntry(entries []os.DirEntry, name string) bool {
	for _, e := range entries {
		if e.Name() == name {
			return true
		}
	}
	return false
}

// findReadme busca README.md en la raíz del repo, sin importar mayúsculas.
// Solo .md: Nephila no abre otros formatos (regla 1).
func findReadme(dir string, entries []os.DirEntry) string {
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(e.Name(), "README.md") {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}

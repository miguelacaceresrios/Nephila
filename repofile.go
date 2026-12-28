package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// repoIndex guarda el último escaneo. Las rutas que pide el frontend se
// validan contra él: solo se lee de repos que Nephila encontró.
type repoIndex struct {
	mu     sync.Mutex
	byPath map[string]Repo
}

var index repoIndex

func (ix *repoIndex) set(rs []Repo) {
	m := make(map[string]Repo, len(rs))
	for _, r := range rs {
		m[r.Path] = r
	}
	ix.mu.Lock()
	ix.byPath = m
	ix.mu.Unlock()
}

// get busca un repo por su ruta. Si todavía no hubo escaneo (p. ej. la API
// de desarrollo recién arrancada), escanea primero.
func (ix *repoIndex) get(path string) (Repo, bool) {
	ix.mu.Lock()
	empty := ix.byPath == nil
	ix.mu.Unlock()
	if empty {
		cfg, err := loadConfig()
		if err != nil {
			return Repo{}, false
		}
		ix.set(scanRoots(cfg.Roots))
	}
	ix.mu.Lock()
	defer ix.mu.Unlock()
	r, ok := ix.byPath[path]
	return r, ok
}

// update vuelve a mirar un solo repo, después de guardar.
func (ix *repoIndex) update(path string) {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	if r, ok := ix.byPath[path]; ok {
		ix.byPath[path] = refreshRepo(r)
	}
}

// refresh revisa el README de cada repo conocido (sin escanear carpetas) y
// devuelve la lista actualizada.
func (ix *repoIndex) refresh() []Repo {
	ix.mu.Lock()
	known := make([]Repo, 0, len(ix.byPath))
	for _, r := range ix.byPath {
		known = append(known, r)
	}
	ix.mu.Unlock()
	out := make([]Repo, 0, len(known))
	for _, r := range known {
		out = append(out, refreshRepo(r))
	}
	// Se actualiza en el lugar, sin pisar un escaneo completo que haya
	// terminado mientras tanto (si el repo ya no está, no se vuelve a meter).
	ix.mu.Lock()
	defer ix.mu.Unlock()
	kept := out[:0]
	for _, r := range out {
		if _, ok := ix.byPath[r.Path]; ok {
			ix.byPath[r.Path] = r
			kept = append(kept, r)
		}
	}
	return kept
}

// Solo se sirven imágenes: es lo único que la vista previa necesita del repo.
var imageTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".svg":  "image/svg+xml",
	".webp": "image/webp",
	".avif": "image/avif",
	".bmp":  "image/bmp",
	".ico":  "image/x-icon",
}

var errOutside = errors.New("la ruta sale del repo")

// resolveRepoImage resuelve rel (relativa a la raíz del repo, con / como
// separador) a una ruta real. Rechaza lo que no sea imagen y lo que, aun
// siguiendo enlaces simbólicos, termine fuera del repo.
func resolveRepoImage(repoPath, rel string) (path, contentType string, err error) {
	ctype, ok := imageTypes[strings.ToLower(filepath.Ext(rel))]
	if !ok {
		return "", "", errors.New("no es una imagen")
	}
	full := filepath.Join(repoPath, filepath.FromSlash(strings.TrimLeft(rel, `/\`)))
	if !within(repoPath, full) {
		return "", "", errOutside
	}
	realRoot, err := filepath.EvalSymlinks(repoPath)
	if err != nil {
		return "", "", err
	}
	real, err := filepath.EvalSymlinks(full)
	if err != nil {
		return "", "", err
	}
	if !within(realRoot, real) {
		return "", "", errOutside
	}
	if fi, err := os.Stat(real); err != nil || fi.IsDir() {
		return "", "", os.ErrNotExist
	}
	return real, ctype, nil
}

func within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

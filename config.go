package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// config vive en ~/.nephila/config.json. Por ahora solo guarda las carpetas
// raíz donde se buscan repos.
type config struct {
	Roots []string `json:"roots"`
}

func configDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".nephila"), nil
}

// loadConfig lee la configuración. Si el archivo no existe usa el Escritorio
// como única raíz; si existe pero está mal escrito, devuelve el error en vez
// de seguir con valores inventados.
func loadConfig() (config, error) {
	var c config
	dir, err := configDir()
	if err != nil {
		return c, err
	}
	path := filepath.Join(dir, "config.json")
	b, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return c, err
	default:
		if err := json.Unmarshal(b, &c); err != nil {
			return c, fmt.Errorf("%s: %w", path, err)
		}
	}
	if len(c.Roots) == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			return c, err
		}
		c.Roots = []string{filepath.Join(home, "Desktop")}
	}
	return c, nil
}

var errBadRoot = errors.New("esa carpeta no existe")

// saveRoots guarda las carpetas donde se buscan repos. Rechaza las que no
// existen: una ruta mal escrita dejaría el menú vacío sin explicar por qué.
func saveRoots(roots []string) error {
	clean := []string{}
	for _, root := range roots {
		root = filepath.Clean(root)
		if info, err := os.Stat(root); err != nil || !info.IsDir() || !filepath.IsAbs(root) {
			return fmt.Errorf("%w: %s", errBadRoot, root)
		}
		if !slices.Contains(clean, root) {
			clean = append(clean, root)
		}
	}
	dir, err := configDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(config{Roots: clean}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "config.json"), append(b, '\n'), 0o644)
}

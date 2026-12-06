package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

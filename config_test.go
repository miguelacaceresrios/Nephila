package main

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

func TestSaveRoots(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	a, b := t.TempDir(), t.TempDir()

	if err := saveRoots([]string{a, b, a + string(filepath.Separator)}); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig()
	if err != nil || !slices.Equal(cfg.Roots, []string{a, b}) {
		t.Fatalf("quedó %v (%v)", cfg.Roots, err)
	}

	// Una carpeta mala no guarda nada: ni ella ni las demás.
	for _, bad := range []string{filepath.Join(a, "no-existe"), "relativa"} {
		if err := saveRoots([]string{b, bad}); !errors.Is(err, errBadRoot) {
			t.Fatalf("%s: %v", bad, err)
		}
	}
	if cfg, _ := loadConfig(); !slices.Equal(cfg.Roots, []string{a, b}) {
		t.Fatalf("se perdió lo guardado: %v", cfg.Roots)
	}
}

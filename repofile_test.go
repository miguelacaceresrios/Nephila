package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveRepoImage(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	mkdirs(t, base, "repo/docs")
	touch(t, base, "repo/docs/logo.png")
	touch(t, base, "repo/secreto.txt")
	touch(t, base, "fuera.png")

	ok := []string{"docs/logo.png", "./docs/logo.png", "/docs/logo.png", "docs/../docs/logo.png"}
	for _, rel := range ok {
		if _, ctype, err := resolveRepoImage(repo, rel); err != nil || ctype != "image/png" {
			t.Errorf("%q: err=%v ctype=%q", rel, err, ctype)
		}
	}

	mal := []string{"../fuera.png", "docs/../../fuera.png", "secreto.txt", "docs/no-existe.png", "docs"}
	for _, rel := range mal {
		if _, _, err := resolveRepoImage(repo, rel); err == nil {
			t.Errorf("%q: quería un error", rel)
		}
	}
}

// Un enlace simbólico dentro del repo que apunta afuera no sirve de puerta.
func TestResolveRepoImageSymlink(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	mkdirs(t, base, "repo")
	touch(t, base, "fuera.png")
	if err := os.Symlink(filepath.Join(base, "fuera.png"), filepath.Join(repo, "link.png")); err != nil {
		t.Skip("no se pueden crear enlaces simbólicos aquí:", err)
	}
	if _, _, err := resolveRepoImage(repo, "link.png"); err == nil {
		t.Error("el enlace simbólico hacia afuera debería rechazarse")
	}
}

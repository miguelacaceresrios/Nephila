package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func mkdirs(t *testing.T, root string, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if err := os.MkdirAll(filepath.Join(root, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func touch(t *testing.T, root, path string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, path), []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanRoots(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root,
		"con-readme/.git",
		"sin-readme/.git",
		"grupo/anidado/.git",
		"con-readme/sub/.git",       // dentro de un repo: no se cuenta
		"node_modules/paquete/.git", // carpeta ignorada
		".oculta/repo/.git",         // carpeta oculta
		"a/b/c/d/profundo/.git",     // más allá de scanDepth
	)
	touch(t, root, "con-readme/README.md")
	touch(t, root, "grupo/anidado/readme.MD")

	repos := scanRoots([]string{root, root}) // la raíz repetida no duplica
	got := map[string]bool{}
	for _, r := range repos {
		got[r.Name] = r.Readme != ""
	}
	want := map[string]bool{"con-readme": true, "sin-readme": false, "anidado": true}
	if len(got) != len(want) {
		t.Fatalf("repos = %v, quería %v", got, want)
	}
	for name, hasReadme := range want {
		if h, ok := got[name]; !ok || h != hasReadme {
			t.Errorf("%s: encontrado=%v readme=%v, quería readme=%v", name, ok, h, hasReadme)
		}
	}
}

// refreshRepo nota un README creado, editado y borrado.
func TestRefreshRepo(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "r/.git")
	r := scanRoots([]string{root})[0]
	if r.Readme != "" {
		t.Fatal("no debería tener README todavía")
	}
	touch(t, root, "r/README.md")
	r = refreshRepo(r)
	if r.Readme == "" || r.Modified == 0 {
		t.Fatalf("no notó el README nuevo: %+v", r)
	}
	antes := r.Modified
	later := time.UnixMilli(antes).Add(2 * time.Second)
	if err := os.Chtimes(r.Readme, later, later); err != nil {
		t.Fatal(err)
	}
	if r = refreshRepo(r); r.Modified <= antes {
		t.Errorf("no notó la edición: %d <= %d", r.Modified, antes)
	}
	if err := os.Remove(r.Readme); err != nil {
		t.Fatal(err)
	}
	if r = refreshRepo(r); r.Readme != "" || r.Modified != 0 {
		t.Errorf("no notó el borrado: %+v", r)
	}
}

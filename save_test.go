package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFile(t *testing.T, path string, b []byte) int64 {
	t.Helper()
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fi.ModTime().UnixMilli()
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSaveRespetaFormato(t *testing.T) {
	casos := []struct {
		nombre, original, editado, quiero string
	}{
		{"LF", "# a\nb\n", "# a\nc\n", "# a\nc\n"},
		{"CRLF", "# a\r\nb\r\n", "# a\nc\n", "# a\r\nc\r\n"},
		{"BOM + CRLF", "\xEF\xBB\xBF# a\r\nb\r\n", "# a\nc\n", "\xEF\xBB\xBF# a\r\nc\r\n"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "README.md")
			writeFile(t, path, []byte(c.original))

			text, mod, err := readForEdit(path)
			if err != nil {
				t.Fatal(err)
			}
			if text != "# a\nb\n" {
				t.Fatalf("readForEdit = %q", text)
			}
			if _, err := saveReadme(path, c.editado, mod); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, path); got != c.quiero {
				t.Errorf("en disco = %q, quería %q", got, c.quiero)
			}
		})
	}
}

// Si el archivo cambió desde que se abrió, no se pisa.
func TestSaveConflicto(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")
	mod := writeFile(t, path, []byte("original\n"))

	later := time.UnixMilli(mod).Add(2 * time.Second)
	if err := os.WriteFile(path, []byte("lo cambió otro programa\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}

	if _, err := saveReadme(path, "mío\n", mod); !errors.Is(err, errConflict) {
		t.Fatalf("err = %v, quería errConflict", err)
	}
	if got := readFile(t, path); got != "lo cambió otro programa\n" {
		t.Errorf("se pisó el archivo: %q", got)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("quedaron temporales: %v", entries)
	}
}

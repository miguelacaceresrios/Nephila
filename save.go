package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// errConflict: el archivo cambió en disco desde que se abrió en el editor.
var errConflict = errors.New("el README cambió en disco desde que lo abriste")

// readForEdit devuelve el README como lo ve el editor: sin BOM y con saltos
// de línea \n. Lo que se quita aquí, saveReadme lo vuelve a poner.
func readForEdit(path string) (text string, modified int64, err error) {
	fi, err := os.Stat(path)
	if err != nil {
		return "", 0, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", 0, err
	}
	b = bytes.TrimPrefix(b, utf8BOM)
	return strings.ReplaceAll(string(b), "\r\n", "\n"), fi.ModTime().UnixMilli(), nil
}

// saveReadme escribe el README que viene del editor. Solo se llama después de
// que el usuario aprobó el diff (regla 3).
//
//   - Si el archivo cambió desde que se abrió (expected no coincide), no
//     escribe y devuelve errConflict: no se pisa trabajo ajeno.
//   - Respeta el formato del original: BOM y saltos \r\n si los tenía, para
//     que el diff que vio el usuario sea el cambio real en el disco.
//   - Escribe en un temporal y lo renombra encima: si algo falla a mitad de
//     camino, el README original queda intacto.
func saveReadme(path, text string, expected int64) (modified int64, err error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	if fi.ModTime().UnixMilli() != expected {
		return 0, errConflict
	}
	orig, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	text = strings.ReplaceAll(text, "\r\n", "\n")
	if bytes.Contains(orig, []byte("\r\n")) {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	out := []byte(text)
	if bytes.HasPrefix(orig, utf8BOM) {
		out = append(append([]byte{}, utf8BOM...), out...)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".nephila-*.tmp")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name()) // no hace nada si el rename ya ocurrió
	if _, err := tmp.Write(out); err != nil {
		tmp.Close()
		return 0, err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return 0, err
	}
	if err := tmp.Close(); err != nil {
		return 0, err
	}
	_ = os.Chmod(tmp.Name(), fi.Mode().Perm())
	if err := os.Rename(tmp.Name(), path); err != nil {
		return 0, err
	}

	nfi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return nfi.ModTime().UnixMilli(), nil
}

// createReadme escribe el primer README de un repo. Si mientras tanto apareció
// uno, no lo pisa.
func createReadme(dir, text string) (path string, modified int64, err error) {
	path = filepath.Join(dir, "README.md")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return "", 0, errConflict
	}
	if err != nil {
		return "", 0, err
	}
	_, err = f.WriteString(text)
	if err = errors.Join(err, f.Close()); err != nil {
		return "", 0, err
	}
	fi, err := os.Stat(path)
	if err != nil {
		return "", 0, err
	}
	return path, fi.ModTime().UnixMilli(), nil
}

package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
)

func registerAPI(mux *http.ServeMux) {
	// Los repos encontrados en las carpetas raíz. El frontend los separa en
	// canales (con README) y "Sin README".
	mux.HandleFunc("GET /api/channels", func(w http.ResponseWriter, r *http.Request) {
		cfg, err := loadConfig()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		repos := scanRoots(cfg.Roots)
		index.set(repos)
		writeJSON(w, map[string]any{"roots": cfg.Roots, "repos": repos})
	})

	// Estado actual de los README de los repos ya escaneados, sin volver a
	// recorrer las carpetas. El frontend lo consulta cada pocos segundos para
	// notar READMEs editados, creados o borrados desde otro programa.
	mux.HandleFunc("GET /api/stamps", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, index.refresh())
	})

	// El README de un repo, renderizado y sanitizado.
	mux.HandleFunc("GET /api/readme", func(w http.ResponseWriter, r *http.Request) {
		repo, ok := index.get(r.URL.Query().Get("repo"))
		if !ok || repo.Readme == "" {
			http.Error(w, "repo desconocido o sin README", http.StatusNotFound)
			return
		}
		text, modified, err := readForEdit(repo.Readme)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		html, err := renderMarkdown([]byte(text))
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, map[string]any{"html": html, "markdown": text, "modified": modified})
	})

	// Renderiza el texto del editor, para la vista previa en vivo.
	mux.HandleFunc("POST /api/render", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Markdown string }
		if !decodeJSON(w, r, &body) {
			return
		}
		html, err := renderMarkdown([]byte(body.Markdown))
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, map[string]string{"html": html})
	})

	// Revisa el texto del editor. Con el repo se revisan además las rutas
	// relativas contra sus archivos.
	mux.HandleFunc("POST /api/lint", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Repo, Markdown string }
		if !decodeJSON(w, r, &body) {
			return
		}
		repoPath := ""
		if repo, ok := index.get(body.Repo); ok {
			repoPath = repo.Path
		}
		writeJSON(w, lintMarkdown([]byte(body.Markdown), repoPath))
	})

	// Guarda el README. El frontend solo lo llama después de que el usuario
	// aprobó el diff (regla 3). "expected" es la fecha de modificación que
	// tenía el archivo al abrirlo: si no coincide, 409 y no se escribe nada.
	mux.HandleFunc("POST /api/save", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Repo     string
			Markdown string
			Expected int64
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		repo, ok := index.get(body.Repo)
		if !ok || repo.Readme == "" {
			http.Error(w, "repo desconocido o sin README", http.StatusNotFound)
			return
		}
		modified, err := saveReadme(repo.Readme, body.Markdown, body.Expected)
		if errors.Is(err, errConflict) {
			writeError(w, http.StatusConflict, err)
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, map[string]int64{"modified": modified})
	})

	// Imágenes locales del repo, para las rutas relativas del README.
	mux.HandleFunc("GET /api/repo-file", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		repo, ok := index.get(q.Get("repo"))
		if !ok {
			http.Error(w, "repo desconocido", http.StatusNotFound)
			return
		}
		path, ctype, err := resolveRepoImage(repo.Path, q.Get("file"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		f, err := os.Open(path)
		if err != nil {
			writeError(w, http.StatusNotFound, err)
			return
		}
		defer f.Close()
		fi, err := f.Stat()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Un SVG abierto como documento no puede correr scripts.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
		http.ServeContent(w, r, "", fi.ModTime(), f)
	})

	mux.HandleFunc("GET /api/highlight.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		_, _ = w.Write([]byte(highlightCSS))
	})

	mux.HandleFunc("GET /api/templates", func(w http.ResponseWriter, r *http.Request) {
		ts, err := builtinTemplates()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, ts)
	})

	// Abre un enlace externo en el navegador del sistema. Solo http(s).
	mux.HandleFunc("POST /api/open-url", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ URL string }
		if !decodeJSON(w, r, &body) {
			return
		}
		u, err := url.Parse(body.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			http.Error(w, "solo enlaces http(s)", http.StatusBadRequest)
			return
		}
		if err := openBrowser(u.String()); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func openBrowser(u string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	return cmd.Start()
}

// decodeJSON lee el cuerpo de un POST. Exigir Content-Type JSON obliga a un
// preflight CORS: otra página no puede mandar esto con un formulario simple.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "se esperaba JSON", http.StatusUnsupportedMediaType)
		return false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, err error) {
	http.Error(w, err.Error(), code)
}

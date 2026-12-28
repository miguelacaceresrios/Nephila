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

	// Las carpetas donde se buscan repos.
	mux.HandleFunc("PUT /api/roots", func(w http.ResponseWriter, r *http.Request) {
		var roots []string
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&roots); err != nil {
			http.Error(w, "datos mal formados", http.StatusBadRequest)
			return
		}
		if err := saveRoots(roots); errors.Is(err, errBadRoot) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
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
		if !ok {
			http.Error(w, "repo desconocido", http.StatusNotFound)
			return
		}
		if repo.Readme == "" {
			writeJSON(w, map[string]any{"html": "", "markdown": "", "modified": 0})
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
		if !ok {
			http.Error(w, "repo desconocido", http.StatusNotFound)
			return
		}
		var modified int64
		var err error
		if repo.Readme == "" {
			repo.Readme, modified, err = createReadme(repo.Path, body.Markdown)
		} else {
			modified, err = saveReadme(repo.Readme, body.Markdown, body.Expected)
		}
		if errors.Is(err, errConflict) {
			writeError(w, http.StatusConflict, err)
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		index.update(repo.Path)
		writeJSON(w, map[string]any{"modified": modified, "readme": repo.Readme})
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

	// El catálogo: primero las del usuario. Con ?repo= vienen completadas con
	// los datos de ese repo.
	mux.HandleFunc("GET /api/templates", func(w http.ResponseWriter, r *http.Request) {
		builtin, err := builtinTemplates()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		ts := append(ownTemplates(), builtin...)
		if repo, ok := index.get(r.URL.Query().Get("repo")); ok {
			f := readFacts(repo)
			for i := range ts {
				ts[i].Body = f.fill(ts[i].Body, ts[i].Lang)
			}
		}
		writeJSON(w, ts)
	})

	mux.HandleFunc("POST /api/templates", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Repo, Title, Lang, Markdown string }
		if !decodeJSON(w, r, &body) {
			return
		}
		repo, ok := index.get(body.Repo)
		if !ok {
			http.Error(w, "repo desconocido", http.StatusNotFound)
			return
		}
		t, err := saveOwnTemplate(body.Title, body.Lang, body.Markdown, readFacts(repo))
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, t)
	})

	// Lo que ayuda a escribir este README: bloques, plantilla sugerida e ideas.
	mux.HandleFunc("POST /api/assist", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Repo, Markdown, Lang string }
		if !decodeJSON(w, r, &body) {
			return
		}
		repo, ok := index.get(body.Repo)
		if !ok {
			http.Error(w, "repo desconocido", http.StatusNotFound)
			return
		}
		f := readFacts(repo)
		blocks, err := blocksFor(body.Lang, f)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, map[string]any{
			"name": f.Name, "description": f.Description, "suggested": f.Kind,
			"blocks": blocks, "ideas": ideasFor(f, body.Markdown),
		})
	})

	mux.HandleFunc("POST /api/banner", func(w http.ResponseWriter, r *http.Request) {
		var body Banner
		if !decodeJSON(w, r, &body) {
			return
		}
		svg, err := body.svg()
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, map[string]string{"svg": svg})
	})

	// Escribe el banner en el repo. El frontend solo lo llama con el botón que
	// dice dónde se va a guardar (regla 3).
	mux.HandleFunc("POST /api/banner/save", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Repo   string
			Banner Banner
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		repo, ok := index.get(body.Repo)
		if !ok {
			http.Error(w, "repo desconocido", http.StatusNotFound)
			return
		}
		path, err := saveBanner(repo, body.Banner)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, map[string]string{"path": path})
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

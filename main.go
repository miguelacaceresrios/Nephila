package main

import (
	"embed"
	"flag"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// El frontend compilado (frontend/dist) va adentro del binario. Hay que
// correr `npm run build` en frontend/ antes de `go build`.
//
//go:embed all:frontend/dist
var frontendFS embed.FS

// El ícono de la ventana y de la barra de tareas. El del .exe va aparte, en
// rsrc_windows_*.syso (ver `make icons`).
//
//go:embed assets/nephila.png
var appIcon []byte

// externalLinks abre en el navegador los enlaces a otros sitios, para que no
// se carguen adentro de la ventana de Nephila.
const externalLinks = `
document.addEventListener("click", (e) => {
	const a = e.target.closest && e.target.closest("a[href]");
	if (!a || a.origin === location.origin) return;
	e.preventDefault();
	fetch("/api/open-url", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ url: a.href }) });
}, true);`

func main() {
	dev := flag.Bool("serve", false, "solo la API en "+devAddr+", para desarrollar con `npm run dev`")
	flag.Parse()
	if *dev {
		log.Fatal(serveDev())
	}

	dist, err := fs.Sub(frontendFS, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}

	// Igual que en Apus: el frontend le habla a Go por HTTP, pero dentro del
	// proceso (el handler de Wails). No se abre ningún puerto.
	mux := http.NewServeMux()
	registerAPI(mux)
	mux.Handle("/", application.AssetFileServerFS(dist))

	var win *application.WebviewWindow
	app := application.New(application.Options{
		Name:   "Nephila",
		Icon:   appIcon,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Assets: application.AssetOptions{Handler: mux, DisableLogging: true},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "nephila",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if win != nil {
					win.Restore()
					win.Show()
					win.Focus()
				}
			},
		},
	})
	win = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Nephila",
		Width:            1280,
		Height:           800,
		MinWidth:         960,
		MinHeight:        640,
		URL:              "/",
		JS:               externalLinks,
		BackgroundColour: application.NewRGB(233, 235, 238),
		InitialPosition:  application.WindowCentered,
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"fmt"
	"net"
	"net/http"
)

// devAddr es donde escucha `go run . -serve`, el modo de desarrollo: Vite
// sirve el frontend con recarga en caliente y le pasa /api a esta dirección.
const devAddr = "127.0.0.1:34115"

// serveDev atiende solo la API, solo en 127.0.0.1 y solo si el Host es local
// (así una página cualquiera no puede usar DNS rebinding para leer los repos).
func serveDev() error {
	mux := http.NewServeMux()
	registerAPI(mux)
	guard := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "127.0.0.1" && host != "localhost" {
			http.Error(w, "host no permitido", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
	fmt.Printf("API de desarrollo en http://%s — abre el frontend con `npm run dev` en frontend/\n", devAddr)
	return http.ListenAndServe(devAddr, guard)
}

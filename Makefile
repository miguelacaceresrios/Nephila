# En Windows sin make, usa scripts/build.ps1: hace lo mismo.

GO ?= go
LDFLAGS := -s -w

.PHONY: build windows frontend test dev icons

## frontend: compila el frontend Svelte en frontend/dist (va embebido en el binario)
frontend:
	cd frontend && npm install && npm run build

## build: frontend + binario para esta máquina en dist/
build: frontend
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o dist/ .

## windows: dist/nephila.exe sin consola
windows: frontend
	GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS) -H=windowsgui" -o dist/nephila.exe .

## test: vet, pruebas de Go y chequeo de tipos del frontend
test:
	$(GO) vet ./...
	$(GO) test ./...
	cd frontend && npm run check

## dev: la API en 127.0.0.1:34115; en otra terminal, `cd frontend && npm run dev`
dev:
	$(GO) run . -serve

## icons: regenera assets/nephila.{ico,png} y el ícono del .exe (rsrc_windows_*.syso;
## baja go-winres la primera vez). assets/nephila.svg se edita a mano.
icons:
	$(GO) run ./tools/icongen
	$(GO) run github.com/tc-hib/go-winres@v0.3.3 simply --icon assets/nephila.ico --arch amd64,arm64 		--manifest gui --product-name Nephila --file-description "Nephila: teje tus READMEs hilo por hilo" 		--original-filename nephila.exe --out rsrc

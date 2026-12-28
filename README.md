<img src="assets/nephila.svg" alt="" width="88">

# Nephila

> Un canal para cada README.

![Menú con un canal por cada repo](docs/menu.webp)
 
**Nephila** es una app de escritorio hecha para **una sola cosa**: arreglar y editar archivos `README.md` de forma cómoda. No es un editor de Markdown genérico ni un IDE. Abre tus READMEs, te muestra qué está roto y te deja dejarlos limpios sin pelearte con la vista previa.
 
La interfaz se inspira en el menú de canales de la Wii: cada repositorio es un **canal** dentro de una cuadrícula. Entras a un canal y estás editando su README.
 
> **Estado:** en desarrollo. Ya funcionan el menú de canales, el editor con vista previa, las plantillas, los bloques, los banners, la revisión con arreglos automáticos y el diff antes de guardar. Falta el primer release.
 
---
 
## Contenido
 
- [Por qué](#por-qué)
- [Cómo funciona](#cómo-funciona)
- [Funciones](#funciones)
- [Qué no es](#qué-no-es)
- [Stack](#stack)
- [Roadmap](#roadmap)
- [Licencia](#licencia)
 
---
 
## Por qué
 
Los READMEs se degradan. Con el tiempo aparecen links rotos, imágenes con rutas que ya no existen, una tabla de contenido que nadie actualiza, títulos que saltan de `#` a `###` y bloques de código sin lenguaje. Arreglar eso a mano, repo por repo, es tedioso. Nephila junta todos tus READMEs en un mismo lugar y te deja revisarlos y corregirlos rápido.
 
## Cómo funciona
 
1. **Menú de canales.** Eliges una o varias carpetas raíz y Nephila busca los repos que tienen `README.md`. Cada uno aparece como un tile en la cuadrícula, con el nombre del repo y una vista en miniatura del README. Los tiles vacíos completan la grilla, igual que en la Wii. Abajo a la izquierda eliges las carpetas; a la derecha está la lista de los que tienen problemas, del peor al menos grave.
2. **Entrar al canal.** Al hacer clic en un tile ya estás editando: las ayudas a la izquierda, el Markdown en el centro y, a la derecha, la vista previa como la muestra GitHub.

![Editor con el banner recién creado](docs/editor.webp)

3. **Revisión.** Un panel lateral lista los problemas que se detectaron. Para cada uno puedes saltar a la línea donde está o aplicar el arreglo automático.
4. **Guardar.** Antes de escribir al disco ves un diff de los cambios. Nephila no toca nada sin que lo confirmes.
 
## Funciones
 
### Navegación
- Cuadrícula de canales con paginación lateral (las flechas de la Wii)
- Escaneo de carpetas raíz configurables
- Indicador por tile de cuántos problemas tiene ese README
- Búsqueda y filtro de canales
 
### Editor
- Vista dividida: editor y vista previa con scroll sincronizado
- Vista previa en GitHub Flavored Markdown: tablas, task lists, alertas (`> [!NOTE]`), footnotes, bloques de código con resaltado
- Las imágenes y links relativos se resuelven contra la carpeta del repo
 
### Revisión y arreglos
| Problema | Detecta | Arreglo automático |
|---|---|---|
| Links internos (anclas) rotos | ✓ | Sugerencia de ancla más cercana |
| Rutas relativas a archivos o imágenes inexistentes | ✓ | — |
| Saltos en la jerarquía de títulos (`#` → `###`) | ✓ | ✓ |
| Tabla de contenido desactualizada | ✓ | ✓ (regenerar) |
| Bloques de código sin lenguaje | ✓ | Sugerencia |
| Espacios al final de línea / saltos de línea inconsistentes | ✓ | ✓ |
| Imágenes sin texto alternativo | ✓ | — |
| Links externos caídos | Opcional (requiere red) | — |
 
### Ayudas para escribir
- **Ideas:** lo que le falta a ese README según lo que hay en el repo. Si tienes Docker, CI o pruebas y no lo cuentas, te lo dice y te da el bloque.
- **Bloques:** 20 piezas para insertar donde está el cursor, desde secciones completas hasta tablas, alertas, diagramas e imágenes para tema claro y oscuro.
- **Plantillas:** portafolio, producto para negocios, web o API, librería, CLI, app de escritorio, bot, juego, mod, extensión, perfil de GitHub y una esencial. Se completan con el nombre, el dueño, la licencia y el autor del repo, y se sugiere la que mejor le queda.
- **Las tuyas:** guarda cualquier README como plantilla. Quedan en `~/.nephila/templates/`.
- **Banner:** tres dibujos, el color que quieras y vista previa al instante. Es un SVG dentro del repo.

Todo está en español e inglés. Los repos sin README se crean desde **Plantillas › Sin README**.

## Qué no es
 
- No es un editor de Markdown de propósito general. Solo abre archivos `README.md`.
- No hace commits ni push. Para eso está [Apus](https://github.com/miguelacaceresrios/apus-affinis).
- No sube nada a ningún servicio. Todo pasa en local.
 
## Stack

- **Go + [Wails v3](https://v3.wails.io/)**: ventana nativa (WebView2 en Windows), escaneo de repos, plantillas y motor de revisión.
- **Svelte 5 + TypeScript + Vite** para la interfaz.

### Desarrollo

```sh
# compilar todo (en Windows sin make: scripts/build.ps1)
make build

# desarrollar la interfaz con recarga en caliente
go run . -serve            # API en 127.0.0.1:34115
cd frontend && npm run dev # http://localhost:5173

# pruebas
make test
```

Las carpetas donde se buscan repos se configuran en `~/.nephila/config.json` (`{"roots": ["C:/ruta"]}`). Sin ese archivo se usa el Escritorio.
 
## Roadmap
 
- [x] Definir el stack
- [x] Escaneo de carpetas y modelo de "canal"
- [x] Cuadrícula de canales (UI tipo Wii)
- [x] Editor con vista previa GFM
- [x] Motor de revisión: primeras reglas (títulos, anclas, TOC)
- [x] Diff antes de guardar
- [x] Arreglos automáticos
- [ ] Bloques y plantillas
- [ ] Empaquetado y primer release
 
## Licencia
 
Por definir.

 

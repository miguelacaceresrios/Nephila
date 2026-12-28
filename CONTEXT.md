# Nephila — Contexto del proyecto

Documento vivo con las decisiones, reglas y conceptos del proyecto. El `README.md` es la cara pública; este archivo es para retomar el contexto rápido y no volver a discutir lo que ya se decidió.

Cada decisión lleva fecha. Si una decisión cambia, se tacha y se escribe la nueva debajo; no se borra.

---

## Qué es

App de escritorio para arreglar y editar **solo** archivos `README.md`. Interfaz inspirada en el menú de canales de la Wii: cada repo es un canal en una cuadrícula y al entrar se edita su README.

## Reglas del proyecto

Estas no se negocian sin una decisión explícita en este archivo.

1. **Solo READMEs.** No es un editor de Markdown general. Si una función solo tiene sentido fuera de un README, no entra.
2. **Local.** Nada se sube a ningún servicio. La única red permitida es la opcional para verificar links externos.
3. **Nunca escribe sin confirmación.** Todo cambio al disco pasa por un diff que el usuario aprueba.
4. **No toca git.** Ni commits ni push; eso es trabajo de Apus.
5. **UI sin formas de pastilla** (chips o badges redondeados) ni indicadores genéricos tipo "· online / offline".

## Glosario

| Término | Significado |
|---|---|
| Canal | Un repo con `README.md`, representado como tile en la cuadrícula |
| Regla | Un chequeo del motor de revisión (ej. "salto de jerarquía de títulos") |
| Arreglo | La corrección automática asociada a una regla, si la tiene |
| Plantilla | Esqueleto completo de un README |
| Bloque | Sección suelta insertable (instalación, licencia, contacto…) |
| Bloque vivo | Bloque compartido entre varios READMEs, marcado con comentarios HTML, que se puede actualizar en todos a la vez |
| Estándar | Uso de una plantilla como esquema: qué secciones debe tener un README y en qué orden |

## Decisiones tomadas

| Fecha | Decisión |
|---|---|
| 2026-12-02 | Nombre: **Nephila** (araña tejedora de seda dorada). ~~Lema: "Teje tus READMEs hilo por hilo."~~ |
| 2026-12-02 | UI basada en el menú de canales de la Wii |
| 2026-12-06 | Repo: `miguelacaceresrios/Nephila` |
| 2026-12-06 | La app tendrá plantillas y bloques |
| 2026-12-06 | Plantillas de serie: Nephila trae un catálogo propio con contenido guía, además de las que guarde el usuario |
| 2026-12-06 | Stack: **Go + Wails v3** (como Apus), frontend **Svelte + TypeScript + Vite** |
| 2026-12-06 | Plantillas de serie en **español e inglés** |
| 2026-12-06 | Los repos sin `README.md` no van en la cuadrícula: se ven en **"Sin README"**, una sub-app dentro del canal Plantillas, desde donde se crea el README con una plantilla |
| 2026-12-06 | Frontend ↔ Go por HTTP en proceso (handler de Wails bajo `/api/`), igual que Apus: sin bindings generados ni CLI `wails3` |
| 2026-12-06 | Vista previa: Go renderiza (goldmark + GFM, footnotes, emoji, alertas, chroma) y sanitiza con bluemonday; el frontend usa `github-markdown-css`. Anclas con el algoritmo de github-slugger |
| 2026-12-06 | Las imágenes externas (badges, URLs) **no se cargan** en la vista previa (regla 2): quedan como un recuadro con su texto alternativo. Las locales se sirven solo si son imágenes y están dentro del repo |
| 2026-12-06 | Editor: CodeMirror 6 + vista previa en vivo (render en Go). Guardar abre un diff (`@codemirror/merge`) y solo escribe al confirmar. Si el archivo cambió en disco desde que se abrió, no se guarda (409). Se respetan BOM y saltos `

` del original; se escribe en un temporal y se renombra |
| 2026-12-06 | Actualización automática: cada 3 s se revisan los README conocidos (`/api/stamps`) y al volver a la ventana se escanea todo |
| 2026-12-06 | ~~Ícono: telaraña blanca sobre cuadrado dorado con la araña al centro (`tools/icongen`, `assets/nephila.svg`)~~ |
| 2026-12-06 | Motor de revisión en Go sobre el mismo AST de la vista previa. Reglas v1: `titulos-saltos`, `ancla-rota` (con sugerencia), `archivo-inexistente`, `toc-desactualizada` (regenera respetando marcador y numeración), `codigo-sin-lenguaje`, `imagen-sin-alt`, `espacios-finales` (respeta el salto forzado de 2 espacios), `salto-final`. Los arreglos son ediciones en bytes sobre el texto revisado y solo se aplican si el editor no cambió desde la revisión |
| 2026-12-06 | Las rutas que salen del repo (`../../releases`, `../../issues`) se tratan como rutas web de GitHub y no se revisan |
| 2026-12-06 | Problemas por canal: esquina doblada con el número, de color según la severidad más alta (regla 5) |
| 2026-12-28 | Un canal abre **directo el editor**. Se quitó la pantalla intermedia "Menú / Editar" del mapeo de la Wii: era un clic que no aportaba |
| 2026-12-28 | Panel de ayudas en el editor: Ideas, Bloques, Plantillas y Banner. Los bloques van en `blocks.yaml` |
| 2026-12-28 | `facts.go` deduce los datos del repo mirando sus archivos (sin ejecutar nada). Lo que no se sabe queda como texto visible, nunca inventado |
| 2026-12-28 | El banner es lo único que se escribe fuera del README: solo con su botón, solo en `assets/readme-banner.svg`, y nunca encima de un archivo que no hizo Nephila |
| 2026-12-28 | Fuera la telaraña y el dorado: no tenían que ver con la app. El ícono es un canal con un README dentro y la curva celeste de la barra. Los colores salen de `app.css` y el celeste es el único acento |
| 2026-12-28 | Lema: "Un canal para cada README." |
| 2026-12-28 | Los dos botones redondos ya hacen algo: carpetas donde buscar repos (`PUT /api/roots`) y pendientes. Se quitó el canal "Bloques (pronto)", porque los bloques viven en el editor |

## Propuestas en discusión

Todavía no son decisiones.

### Stack

**Go + Wails v3**, lo mismo que Apus.

| Capa | Pieza |
|---|---|
| Ventana | Wails v3 (WebView2 en Windows) |
| Backend | Go: escaneo de carpetas, manifiestos, motor de revisión, plantillas, escritura con diff |
| Parser | goldmark + GFM (tablas, task lists, tachado, autolinks) + footnotes + alertas (`> [!NOTE]`) con una extensión propia |
| Anclas | Generador de IDs con el algoritmo de slugs de GitHub (lo necesita la regla de anclas rotas) |
| Resaltado | chroma (goldmark-highlighting) |
| HTML crudo | Se renderiza, pero sanitizado (bluemonday) con una lista parecida a la de GitHub: un `<script>` dentro de un README no puede correr en una ventana con acceso al disco |
| Frontend | Vite + TypeScript, CodeMirror 6 (lint, saltar a línea; `@codemirror/merge` para el diff antes de guardar) |
| Vista previa | `github-markdown-css` |
| Plantillas de serie | Embebidas en el binario con `go:embed`; las del usuario en `~/.nephila/templates/` |

Un solo parser para la vista previa y para las reglas, así las líneas que marca la revisión coinciden con lo que se ve.

Alternativa: **Tauri 2 + comrak** (port en Rust de cmark-gfm, el parser de GitHub). Más fiel en casos raros, pero no reusa nada de Apus.

### Catálogo de plantillas de serie

Cada plantilla trae contenido guía, no solo títulos: un comentario por sección que dice qué va ahí y un ejemplo corto. La app sugiere una según lo que encuentre en el repo.

| Plantilla | Secciones clave | Se sugiere si encuentra |
|---|---|---|
| Esencial | Descripción, instalación, uso, licencia | (por defecto) |
| CLI | Instalación por binario y por gestor, uso con ejemplos, flags, configuración | `bin` en `package.json`, `[[bin]]` en `Cargo.toml`, `package main` sin UI |
| Librería | Instalación, ejemplo mínimo, API, compatibilidad, changelog | `[lib]` en `Cargo.toml`, módulo Go sin `main`, `pyproject.toml` |
| App de escritorio | Captura, descargas por plataforma, funciones, compilar desde el código | Wails, Tauri, Electron |
| Web / API | Stack, variables de entorno, correr en local, endpoints, deploy | `.env.example`, `Dockerfile`, frameworks web |
| Bot | Invitar, comandos, permisos, self-hosting, configuración | discordgo, discord.js, discord.py |
| Juego | Capturas o GIF, controles, cómo jugar, builds, créditos de assets | `project.godot`, `ProjectSettings/` de Unity |
| Mod | Requisitos (loader y versión del juego), instalación, compatibilidad, conflictos conocidos | `manifest.json` de SMAPI |
| Extensión | Instalación desde la tienda y manual, permisos y por qué se piden, uso | `manifest.json` con `manifest_version`, `engines.vscode` |
| Perfil de GitHub | Sobre mí, stack, proyectos destacados, contacto | Repo con el mismo nombre que su dueño |

Para después: datos / investigación, monorepo, lista "awesome", dotfiles.

### Mapeo visual Wii → Nephila

Se toma la sensación, no los recursos de Nintendo: nada de logo Wii, Miis, música, sonidos ni su tipografía. Fuente redondeada libre (M PLUS Rounded 1c o Nunito) y marca de agua propia en los tiles vacíos.

| Wii | Nephila |
|---|---|
| Cuadrícula 4×3 con flechas laterales | Canales (repos), paginados |
| Canales de sistema al inicio (Disco, Tienda…) | Canales fijos: **Plantillas** y **Bloques** |
| Tile vacío con marca de agua | Tile vacío con la marca de Nephila |
| Hover: el tile se ilumina y crece un poco | Igual, con miniatura del README |
| Pantalla de canal antes de entrar (dos botones abajo) | Vista previa grande con **Menú** / **Editar** |
| Botón redondo abajo a la izquierda | Ajustes: carpetas raíz, tema |
| Hora y fecha al centro | Igual |
| Botón de mensajes abajo a la derecha | Tablón: resumen de problemas de todos los canales |

El número de problemas de cada tile no puede ser un badge redondeado (regla 5): va como esquina doblada o como borde inferior de color.

### Formato de plantillas y bloques

Un `.md` con frontmatter, guardado en `~/.nephila/templates/`:

```markdown
---
name: proyecto-go
description: CLI o app en Go
sections: [titulo, descripcion, instalacion, uso, licencia]
---
# {{repo.name}}
```

- Motor tipo Mustache, sin lógica o con condicionales simples como máximo.
- Variables que se llenan desde el repo: manifiestos (`go.mod`, `package.json`, `Cargo.toml`, `pyproject.toml`, `.csproj`, `project.godot`), git (remote, autor, año) y `LICENSE`.

### Aplicar una plantilla a un README existente

Merge por secciones: se emparejan los títulos existentes con las secciones de la plantilla (con sinónimos), se insertan las que faltan con placeholder y no se toca el contenido existente.

### Marcador de bloque vivo

```markdown
<!-- nephila:block contacto -->
...
<!-- /nephila:block -->
```

## Pendiente de decidir

- [x] Stack → Go + Wails v3 (2026-12-06)
- [ ] Licencia
- [ ] ¿Bloques vivos entran en la v1?
- [x] ¿Plantillas incluidas de serie o solo las del usuario? → De serie y del usuario (2026-12-06)
- [x] Frontend → Svelte (2026-12-06)
- [x] Idioma de las plantillas de serie → Español e inglés (2026-12-06)
- [x] ¿Repos sin `README.md`? → Sub-app "Sin README" dentro de Plantillas (2026-12-06)
- [ ] ¿Cómo elige el usuario el idioma al crear desde plantilla? (por defecto, por repo, o ambos archivos)
- [ ] ¿Opción en Ajustes para cargar imágenes externas en la vista previa? (sería una segunda excepción a la regla 2)
- [ ] Enlaces relativos a otros archivos del repo en la vista previa: hoy no hacen nada
- [ ] Links externos caídos (regla opcional con red, excepción de la regla 2)
- [ ] ¿Las sugerencias (severidad info) cuentan en la esquina del tile, o solo errores y avisos?
- [ ] Scroll sincronizado del editor: hoy es proporcional y solo del editor a la vista previa
- [ ] ¿Soporte multi-idioma (`README.md` + `README.es.md`)?
- [ ] Alcance exacto de la v1

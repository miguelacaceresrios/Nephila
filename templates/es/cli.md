---
name: cli
title: CLI
description: Herramienta de línea de comandos, con instalación, ejemplos y opciones.
sections: [titulo, descripcion, instalacion, uso, opciones, configuracion, licencia]
---
# {{repo.name}}

<!-- Qué hace la herramienta en una frase, empezando por un verbo: "Renombra fotos según su fecha EXIF". -->
{{repo.description}}

<!-- Lo que más convence en un CLI es ver una ejecución real. Pega un comando con su salida, o un GIF grabado con vhs o asciinema. -->

```console
$ {{repo.name}} --help
```

## Instalación

<!-- Ofrece al menos dos caminos: el binario ya compilado (para quien no tiene el lenguaje) y el gestor de paquetes del lenguaje. -->

### Binario

Descarga el archivo para tu sistema desde [Releases](../../releases) y ponlo en una carpeta que esté en tu `PATH`.

### Desde el código

```sh
# p. ej. go install github.com/{{repo.owner}}/{{repo.name}}@latest
```

## Uso

<!-- Empieza por el caso más común y luego dos o tres variaciones. Cada ejemplo con una línea que explique qué hace. -->

```sh
# el caso más común
{{repo.name}} <archivo>
```

## Opciones

<!-- Una fila por flag. Si hay muchas, deja aquí las importantes y remite a --help. -->

| Flag | Qué hace | Por defecto |
|---|---|---|
| `-h`, `--help` | Muestra la ayuda | |
| `-v`, `--version` | Muestra la versión | |

## Configuración

<!-- Dónde se guarda el archivo de configuración, qué variables de entorno lee y en qué orden se aplican. Borra la sección si no hay. -->

## Licencia

[{{license.name}}](LICENSE) © {{year}} {{author}}

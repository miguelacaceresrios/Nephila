---
name: web
title: Web o API
description: "Levantarla en local, variables de entorno, rutas y despliegue."
sections: [captura, ejecutar, variables, rutas, despliegue, licencia]
---
# {{repo.name}}

{{repo.description}}

![Pantalla principal](docs/captura.png)

## Ejecutar en local

```sh
cp .env.example .env
docker compose up --build
```

<!-- Di qué dirección abrir y con qué usuario de prueba entrar. -->

## Variables de entorno

| Variable | Para qué sirve | Obligatoria |
| --- | --- | --- |
| `NOMBRE` | | Sí |

## Rutas principales

| Método y ruta | Qué hace |
| --- | --- |
| `GET /salud` | |

## Desplegar

<!-- Qué cambia en producción: dominio, HTTPS, copias de seguridad. -->

## Licencia

[{{license.name}}](LICENSE) © {{year}} {{author}}

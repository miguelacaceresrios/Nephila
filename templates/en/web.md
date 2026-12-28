---
name: web
title: Web or API
description: "Run it locally, environment variables, routes and deployment."
sections: [screenshot, run, variables, routes, deploy, license]
---
# {{repo.name}}

{{repo.description}}

![Main screen](docs/screenshot.png)

## Run locally

```sh
cp .env.example .env
docker compose up --build
```

<!-- Say which address to open and which test user to sign in with. -->

## Environment variables

| Variable | What it is for | Required |
| --- | --- | --- |
| `NAME` | | Yes |

## Main routes

| Method and route | What it does |
| --- | --- |
| `GET /health` | |

## Deploy

<!-- What changes in production: domain, HTTPS, backups. -->

## License

[{{license.name}}](LICENSE) © {{year}} {{author}}

---
name: cli
title: CLI
description: Command-line tool, with installation, examples and options.
sections: [titulo, descripcion, instalacion, uso, opciones, configuracion, licencia]
---
# {{repo.name}}

<!-- What the tool does in one sentence, starting with a verb: "Renames photos by their EXIF date". -->
{{repo.description}}

<!-- What sells a CLI is seeing a real run. Paste a command with its output, or a GIF recorded with vhs or asciinema. -->

```console
$ {{repo.name}} --help
```

## Installation

<!-- Offer at least two ways: a prebuilt binary (for people without the toolchain) and the language's package manager. -->

### Binary

Download the file for your system from [Releases](../../releases) and put it in a folder on your `PATH`.

### From source

```sh
# e.g. go install github.com/{{repo.owner}}/{{repo.name}}@latest
```

## Usage

<!-- Start with the most common case, then two or three variations. Each example with one line saying what it does. -->

```sh
# the most common case
{{repo.name}} <file>
```

## Options

<!-- One row per flag. If there are many, keep the important ones here and point to --help. -->

| Flag | What it does | Default |
|---|---|---|
| `-h`, `--help` | Shows help | |
| `-v`, `--version` | Shows the version | |

## Configuration

<!-- Where the config file lives, which environment variables it reads and in what order they apply. Delete this section if there is none. -->

## License

[{{license.name}}](LICENSE) © {{year}} {{author}}

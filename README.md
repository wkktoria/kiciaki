# kiciaki

A small command-line tool that fetches a cat image from [cataas.com](https://cataas.com), shows it in the terminal using the kitty graphics protocol, and optionally saves it to `~/Downloads/<name>.png` (default `cat.png`).

![Example cat image generated with kiciaki -text "kiciaki"](docs/demo.png)

## Table of Contents

- [Requirements](#requirements)
- [Install](#install)
- [Tests](#tests)
- [Usage](#usage)
- [Project structure](#project-structure)
- [Roadmap](#roadmap)

## Requirements

- Go 1.27+
- A terminal that supports the kitty graphics protocol (for example, kitty)

## Install

```sh
go install github.com/wkktoria/kiciaki/cmd/kiciaki@latest
```

Or run it from a clone without installing:

```sh
go run ./cmd/kiciaki
```

## Tests

Run the test suite:

```sh
go test ./...
```

With race detection and coverage:

```sh
go test -race -cover ./...
```

The `internal/cataas` tests use a stubbed HTTP transport, so they run offline without hitting `cataas.com`.

## Usage

```sh
kiciaki [flags]
```

Flags:

| Flag | Description |
| --- | --- |
| `-text string` | Text to place on the cat image |
| `-mood string` | Cat mood to request |
| `-width int` | Width of the image (default `600`) |
| `-height int` | Height of the image (default `400`) |

Examples:

```sh
kiciaki
kiciaki -text "hello"
kiciaki -mood happy -text "nice day"
kiciaki -width 800 -height 600
```

After the image is displayed, you are prompted:

```text
save? [y]es/[n]o
```

Answering `y` or `yes` asks for a file name:

```text
image name? (the default is 'cat')
```

Pressing Enter keeps the default name `cat`. The image is saved to `~/Downloads/<name>.png`, creating the `Downloads` directory if needed. Existing files with the same name are overwritten. Pressing Enter at the save prompt skips saving.

## Project structure

```text
cmd/kiciaki/      CLI entry point and local file saving
internal/cataas/  cataas HTTP client
docs/             documentation assets
```

## Roadmap

- [x] Allow choosing the saved image filename
- [x] Allow configuring the image dimensions

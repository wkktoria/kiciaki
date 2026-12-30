# kiciaki

A small command-line tool that fetches a cat image from [cataas.com](https://cataas.com), shows it in the terminal using the kitty graphics protocol, and optionally saves it to `~/Downloads/cat.png`.

![Example cat image generated with kiciaki -text "kiciaki"](docs/demo.png)

## Table of Contents

- [Requirements](#requirements)
- [Build](#build)
- [Tests](#tests)
- [Usage](#usage)
- [Project structure](#project-structure)
- [Roadmap](#roadmap)

## Requirements

- Go 1.27+
- A terminal that supports the kitty graphics protocol (for example, kitty)

## Build

```sh
go build -o kiciaki ./cmd
```

Or run directly:

```sh
go run ./cmd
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

Examples:

```sh
kiciaki
kiciaki -text "hello"
kiciaki -mood happy -text "nice day"
```

After the image is displayed, you are prompted:

```text
save? [y]es/[n]o
```

Answering `y` or `yes` saves the image to `~/Downloads/cat.png`, creating the `Downloads` directory if needed. Existing `cat.png` files are overwritten.

## Project structure

```text
cmd/              CLI entry point and local file saving
internal/cataas/  cataas HTTP client
docs/             documentation assets
```

## Roadmap

- [ ] Allow choosing the saved image filename
- [ ] Allow configuring the image dimensions

# GoShip

[![CI](https://github.com/skhome/goship/actions/workflows/ci.yml/badge.svg)](https://github.com/skhome/goship/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/skhome/goship)](https://goreportcard.com/report/github.com/skhome/goship)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

GoShip is a build and release automation tool with deep plugin support.
It runs a pipeline of steps against a plugin system, so releases can be tailored
per project without bespoke scripting.

> **Status:** early development. The API and configuration format are not
> stable yet.

GoShip took inspiration from [GoReleaser](https://goreleaser.com), but aims
to provide a deeper self-customization system: every stage of the pipeline is
driven by plugins that can be composed, extended, and replaced per project.

## Features

- **Pipeline-based releases** — steps run in a configured order; the first
  error stops the run.
- **Plugin architecture** — plugins extend what the pipeline can do.
  Built-in plugins are compiled into the binary; external plugins are
  separate processes speaking JSON-RPC 2.0 over stdio (LSP-style framing).
- **Declarative configuration** — `.goship.yaml`, `.goship.yml` or
  `.goship.toml` in the working directory.
- **Cross-compilation first-class** — the built-in `go` plugin builds for a
  matrix of `GOOS`/`GOARCH` targets in one pass.

## Installation

```sh
go install github.com/skhome/goship@latest
```

Or build from source:

```sh
task build   # produces dist/goship
```

Requires [Task](https://taskfile.dev) for the development tasks.

## Quick start

1. Create a configuration file, e.g. `.goship.yaml`:

   ```yaml
   version: 1

   project: myapp
   dist: dist

   plugins:
     - name: go
       builds:
         - id: myapp
           main: .
           binary: myapp
           goos:
             - linux
             - darwin
             - windows
           goarch:
             - amd64
             - arm64
           env:
             - "CGO_ENABLED=0"
   ```

2. Run the build pipeline:

   ```sh
   goship build
   ```

## Configuration

GoShip looks for a configuration file in this order:

1. The path given by the `GOSHIP_CONFIG_FILE` environment variable
2. `.goship.yaml`
3. `.goship.yml`
4. `.goship.toml`

The workspace directory can be overridden with `GOSHIP_WORKSPACE_DIR`.

Plugin configuration accepts arbitrary extra keys per plugin; these are
passed through to the plugin as part of its `initialize` params.

## Plugins

| Plugin | Type     | Purpose                                         |
| ------ | -------- | ----------------------------------------------- |
| `go`   | built-in | cross-compiles Go builds from the config matrix |
| `git`  | built-in | git integration for the pipeline                |

External plugins are standalone executables that implement the JSON-RPC 2.0
protocol over stdio (see [`api/plugin`](api/plugin)) and can be implemented
in any language that supports JSON-RPC 2.0.

## Development

```sh
task build          # build dist/goship with version info
task test           # run all tests
task lint           # run all linters
task lint:fix       # auto-fix lint issues
```

## License

Apache-2.0 — see [LICENSE](LICENSE).

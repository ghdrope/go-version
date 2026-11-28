# go-version

A small Go package that gives every binary the same `version` output: version, git commit, build date, Go version and platform.

I use it in all my Go projects, so the version command looks the same everywhere and the values come from the same build step.

## Why `-ldflags` and not `runtime/debug`

Go already embeds some build info (`debug.ReadBuildInfo`), but it depends on the `.git` directory being there at build time, which Docker builds usually don't have, and it has no build date. With `-ldflags`, CI sets the values explicitly, from the release tag.

## Usage

```bash
go get github.com/ghdrope/go-version
```

```go
fmt.Println(version.String())
```

```text
Version   : v1.0.0
GitCommit : abc123
BuildDate : 2026-01-01
GoVersion : go1.27.4
Platform  : linux/amd64
```

`version.Short()` returns only the version (e.g. `v1.0.0`), handy in scripts, and `version.Version`, `version.GitCommit` and `version.BuildDate` can be read directly.

Without `-ldflags` (e.g. `go run`), the values default to `development`, `none` and `unknown`.

## Setting the values at build time

```bash
go build -ldflags "
  -X github.com/ghdrope/go-version.Version=$(git describe --tags)
  -X github.com/ghdrope/go-version.GitCommit=$(git rev-parse HEAD)
  -X github.com/ghdrope/go-version.BuildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
```

A test builds a real binary with these flags, so a renamed variable, which would make `-X` silently do nothing, fails CI.

See [wis2-ingest](https://github.com/ghdrope/wis2-ingest) for a full example: the [`version` command](https://github.com/ghdrope/wis2-ingest/blob/main/cmd/version.go) and the [Makefile](https://github.com/ghdrope/wis2-ingest/blob/main/Makefile).

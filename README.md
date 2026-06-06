# cf-cache

[![CI](https://github.com/DiyRex/cf-cache/actions/workflows/ci.yml/badge.svg)](https://github.com/DiyRex/cf-cache/actions/workflows/ci.yml)
[![Release](https://github.com/DiyRex/cf-cache/actions/workflows/release.yml/badge.svg)](https://github.com/DiyRex/cf-cache/actions/workflows/release.yml)

A tiny, dependency-free Go CLI for purging Cloudflare cache. Runs on
**Linux, macOS, and Windows** (amd64 + arm64).

It resolves the **zone** that owns a hostname automatically (e.g.
`zeus.zuselab.dev` → zone `zuselab.dev`), shows you exactly **what zone,
domain, and URL** it is about to touch, then purges.

```
Cloudflare cache purge
  Zone    zuselab.dev  (a1b2c3...)
  Domain  zeus.zuselab.dev
  URLs
    • https://zeus.zuselab.dev

✓ Purged 1 URL(s) from zuselab.dev
```

## Install

### Download a release (recommended)

Grab the archive for your platform from the
[Releases page](https://github.com/DiyRex/cf-cache/releases), extract it, and
put the `cf-cache` binary on your `PATH`.

```sh
# Linux / macOS example
tar -xzf cf-cache_*_linux_amd64.tar.gz
sudo install cf-cache /usr/local/bin/

# Verify integrity against the published checksums
sha256sum -c checksums.txt
```

On Windows, extract the `.zip` and add the folder to your `PATH` (or drop
`cf-cache.exe` somewhere already on `PATH`).

### go install

```sh
go install github.com/diyrex/cf-cache@latest   # installs to $(go env GOPATH)/bin
```

### Build from source

```sh
git clone git@github.com:DiyRex/cf-cache.git && cd cf-cache
make            # builds ./bin/cf-cache for the current platform
make install    # copies it to $GOBIN or ~/go/bin
```

The binary is statically linked (`CGO_ENABLED=0`) with **zero third-party
dependencies**.

## Token

Create a Cloudflare API token with the **Zone → Cache Purge** permission for
the target zone(s), then save it once:

```sh
cf-cache --token cf_xxxxxxxxxxxxxxxxxxxx

# Safer: read from stdin so the token never appears in shell history or `ps`
printf '%s' "$CF_TOKEN" | cf-cache --token -
```

It is stored at `~/.config/cf-cache/config.json` (`%APPDATA%`/XDG-aware) with
`0600` permissions, written atomically.

Resolution order (highest priority first):

1. `--token` flag (use `-` to read from stdin)
2. `CF_API_TOKEN` / `CLOUDFLARE_API_TOKEN` env var
3. saved config file

## Usage

```sh
# Purge a single URL (most common)
cf-cache clear https://zeus.zuselab.dev

# Purge several specific assets at once (must share one host)
cf-cache clear https://zeus.zuselab.dev/app.css https://zeus.zuselab.dev/main.js

# Purge the ENTIRE cache for the zone (asks for confirmation)
cf-cache clear --all https://zeus.zuselab.dev
cf-cache clear --all -y https://zeus.zuselab.dev   # skip the prompt

# One-off token without saving
cf-cache clear --token cf_xxx https://zeus.zuselab.dev

cf-cache help
cf-cache version
```

## Exit codes

| Code | Meaning                          |
|------|----------------------------------|
| 0    | success                          |
| 1    | runtime error / aborted          |
| 2    | usage error (bad flags/args)     |

## Security

- **Token at rest** is stored `0600` and written atomically (temp file +
  `rename`) so a pre-existing file can't keep looser permissions and readers
  never see a partial write.
- **Token in transit** uses HTTPS with a TLS 1.2 minimum and standard
  certificate verification (no `InsecureSkipVerify`).
- **Token off the process table** — `--token -` reads from stdin so the secret
  isn't visible to other users via `ps`.
- **Bounded responses** — API response bodies are read through a 4 MiB limit.
- **Output is redacted** — tokens are masked (`cf_a…wxyz`) in all output.
- **Supply chain** — `go vet` + `govulncheck` run in CI; releases ship SHA-256
  checksums and an SBOM per artifact.

## Releasing (maintainers)

Releases are automated with [GoReleaser](https://goreleaser.com) via GitHub
Actions. Tag a commit and push:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The `Release` workflow cross-compiles all platforms, builds archives, generates
checksums + SBOMs, and publishes a GitHub Release with the artifacts attached.

Test the pipeline locally without publishing:

```sh
goreleaser release --snapshot --clean
```

## License

[MIT](LICENSE)

# claudecrate

Run [Claude Code](https://www.npmjs.com/package/@anthropic-ai/claude-code)
sessions inside disposable Docker containers, using named **profiles** —
no more copying a `Dockerfile` and a long `docker compose run` command into
every repository.

```
claudecrate run                # auto-pick a profile, start a session
claudecrate run --profile golang
claudecrate list
claudecrate init my-profile
claudecrate doctor
```

The only runtime dependency is **Docker**. A Go toolchain is *not* required to
use claudecrate — install a prebuilt binary below.

## Install

The installer downloads a prebuilt binary from
[GitHub Releases](https://github.com/ramonoliveiraxyz/claudecrate/releases) and
puts it on your `PATH`. No Go needed.

**Linux / macOS / WSL2** — installs to `~/.local/bin` and updates your shell
profile's `PATH`:

```sh
curl -fsSL https://raw.githubusercontent.com/ramonoliveiraxyz/claudecrate/main/install.sh | sh
```

**Windows (PowerShell)** — installs to `%LOCALAPPDATA%\Programs\claudecrate` and
adds it to your user `PATH`:

```powershell
irm https://raw.githubusercontent.com/ramonoliveiraxyz/claudecrate/main/install.ps1 | iex
```

Open a new terminal afterward, then run `claudecrate doctor`. Pin a version with
`CLAUDECRATE_VERSION=v0.1.0` (sh) or `$env:CLAUDECRATE_VERSION="v0.1.0"` (pwsh);
change the destination with `CLAUDECRATE_INSTALL_DIR`.

### Manual download

Prefer to do it yourself? Grab the archive for your OS/arch from the
[latest release](https://github.com/ramonoliveiraxyz/claudecrate/releases/latest),
unpack it, and put `claudecrate` on your `PATH`:

```sh
# Linux x86_64 example — adjust the URL for your OS/arch from the releases page
curl -fsSL https://github.com/ramonoliveiraxyz/claudecrate/releases/latest/download/claudecrate_Linux_x86_64.tar.gz \
  | tar -xz claudecrate
sudo install claudecrate /usr/local/bin/   # or: mv claudecrate ~/.local/bin/
```

macOS builds are `claudecrate_Darwin_x86_64.tar.gz` /
`claudecrate_Darwin_arm64.tar.gz`; Windows is `claudecrate_Windows_x86_64.zip`.
Verify downloads against `checksums.txt` if you like.

### Windows: WSL2 vs. native

claudecrate bind-mounts your project and `~/.claude` into Linux containers, so
**the recommended setup is WSL2** — run it as Linux:

1. Install [Docker Desktop](https://www.docker.com/products/docker-desktop/) and
   enable WSL2 integration for your distro (Settings → Resources → WSL integration).
2. Open your WSL2 distro (e.g. Ubuntu) and run the Linux installer above. Keep
   projects on the Linux filesystem (`~/code/...`, not `/mnt/c/...`) for speed.

The native `claudecrate.exe` (installed by `install.ps1`) also works, but
host-path bind mounts under Docker Desktop are slower and fiddlier than WSL2, and
config lands under `C:\Users\<you>\.config`.

### With Go installed (alternative)

```sh
go install github.com/ramonoliveiraxyz/claudecrate@latest
```

## Quick start

```
claudecrate run                                  # base profile; cwd mounted into the container
cd ~/code/my-go-project && claudecrate run       # auto-picks `golang`
claudecrate run --profile nodejs -- --print hi   # pass args to `claude`
```

The container is removed on exit. Your Claude Code login, history, sessions,
cache, and backups (`~/.claude`) are persisted on the host at
`~/.local/share/claudecrate/claude_config`, so they survive across containers
and profiles.

Each host project is mounted at a unique in-container path
(`/workspace/<basename>-<6hex>`) so Claude Code's `/resume` shows only sessions
from the current project, not every project you've ever opened with
`claudecrate`.

If `ANTHROPIC_API_KEY` is set in your environment, it is forwarded into the
container.

## Commands

| Command            | What it does                                                        |
| ------------------ | ------------------------------------------------------------------- |
| `run`              | Build the profile image if needed, then start an interactive session |
| `build`            | Build a profile's image without starting a session                  |
| `rebuild`          | Rebuild images bypassing the cache (all profiles by default)        |
| `list`             | List available profiles (bundled + user)                            |
| `init NAME`        | Scaffold a new user profile from `base`                             |
| `edit NAME`        | Open a profile's `Dockerfile` in your editor                        |
| `prune`            | Remove claudecrate-managed Docker images                            |
| `doctor`           | Diagnose the local environment                                      |

Global flags: `--version`, `--help`. Run `claudecrate help <command>` for full
details on any command.

### `run [-- CLAUDE_ARGS...]`

Builds the resolved profile's image if it isn't cached, then runs an interactive
Claude Code session in a disposable (`--rm`) container. Everything after a
literal `--` is passed verbatim to `claude` inside the container.

| Flag         | Effect                                                       |
| ------------ | ------------------------------------------------------------ |
| `--profile`  | Profile name; overrides the resolution rules below           |
| `--rebuild`  | Rebuild the image even if a cached one exists                |
| `--no-cache` | Pass `--no-cache` to `docker build` (implies `--rebuild`)    |
| `--dry-run`  | Print the docker command(s) that would run, then exit        |

```
claudecrate run
claudecrate run --profile golang
claudecrate run -- --print "summarize this repo"
claudecrate run --dry-run            # inspect the exact docker invocation
```

### `build`

Builds the image for the resolved profile and prints the resulting image tag.
Profile resolution and `--rebuild` / `--no-cache` behave exactly as for `run`.

| Flag         | Effect                                                       |
| ------------ | ------------------------------------------------------------ |
| `--profile`  | Profile name (mutually exclusive with `--all`)               |
| `--all`      | Build every available profile; prints an OK/FAIL summary     |
| `--rebuild`  | Rebuild even if a cached image exists                        |
| `--no-cache` | Pass `--no-cache` to `docker build` (implies `--rebuild`)    |

With `--all`, a failed profile does not abort the run; a per-profile summary is
printed and a non-zero exit code is returned if any failed.

### `rebuild`

Rebuilds images bypassing the cache. With no flags, rebuilds **every** profile
(equivalent to `build --all --rebuild`); use `--profile NAME` for just one. For
profiles whose manifest declares a registry image, `rebuild` re-pulls that image
so the locally-used image picks up upstream updates (including newer Claude CLI
versions baked into the image). Non-zero exit if any profile fails.

| Flag         | Effect                                          |
| ------------ | ----------------------------------------------- |
| `--profile`  | Rebuild only the named profile instead of all   |
| `--no-cache` | Pass `--no-cache` to `docker build`             |

### `list`

Lists available profiles as a table (`NAME  SOURCE  MODE  DESCRIPTION`) and
prints the user-profiles directory and global config path. `SOURCE` is `user` or
`bundled`; `MODE` is `single` or `multi-container`.

### `init NAME`

Scaffolds a new user profile at `~/.config/claudecrate/profiles/NAME/` by copying
the bundled `base` Dockerfile, then prints the `edit`/`run` commands to continue.
Fails if the profile already exists.

### `edit NAME`

Opens the profile's `Dockerfile` in your editor (`editor:` from global config,
else `$VISUAL`, `$EDITOR`, then `vi` / `notepad` on Windows). Editing a *bundled*
profile first copies it into your user profiles directory as an override, then
opens that copy.

### `prune`

Removes claudecrate-managed Docker images (identified by the
`org.claudecrate.managed=true` label). Images held by a running container are
skipped (reported, not an error).

| Flag         | Effect                                                          |
| ------------ | -------------------------------------------------------------- |
| `--keep`     | Keep images newer than a duration, e.g. `7d`, `2w`, `1m`       |
| `--dry-run`  | List images that would be removed without removing them        |

```
claudecrate prune
claudecrate prune --keep 7d
claudecrate prune --keep 2w --dry-run
```

### `doctor`

Reports `PASS`/`WARN`/`FAIL` for: `docker` on `PATH`, daemon reachable,
`docker compose` v2 available, writable config/data directories, and global YAML
validity. Each failure prints a remediation hint. Exit code 1 if any check
`FAIL`s.

## Profiles

A profile is a directory with a `Dockerfile` and an optional `profile.yaml`.

### Bundled profiles

| Name     | Base image                | Extras                                        |
| -------- | ------------------------- | --------------------------------------------- |
| `base`   | `node:22-bookworm`        | Claude Code + general dev tooling             |
| `nodejs` | `node:22-bookworm`        | `base` + corepack, typescript, ts-node        |
| `golang` | `golang:1.23-bookworm`    | Go toolchain + Node + `gopls`, `dlv`          |

### Auto-detection

When `run` is given no profile and no project config, claudecrate looks
upward from the working directory for:

| Marker         | Profile  |
| -------------- | -------- |
| `go.mod`       | `golang` |
| `package.json` | `nodejs` |

First match wins. Auto-detection only picks a profile that actually exists.

### Resolution order

`run` resolves a profile in this order (first match wins) and prints which
rule fired:

1. `--profile NAME` flag
2. `profile:` in the per-project `.claudecrate`
3. Auto-detection (above)
4. `default_profile:` in the global config
5. `base` (built-in)

### Profile contract

Every profile (bundled or user) must:

- Set `ENTRYPOINT ["claude"]`
- Run as a non-root user `claude`, UID **1000**, home `/home/claude`
- Set `WORKDIR /workspace`
- Have Claude Code (`@anthropic-ai/claude-code`) installed and on `PATH`

### User profiles

```
claudecrate init my-prof          # scaffolds ~/.config/claudecrate/profiles/my-prof/
claudecrate edit my-prof          # opens the Dockerfile in your editor
claudecrate run --profile my-prof # uses your profile
```

`claudecrate edit base` copies the bundled `base` profile into your user
profiles directory as an override, then opens it.

A user profile and a bundled profile with the same name? User wins.

## Configuration

Both files are optional; built-in defaults work fine.

### Global — `~/.config/claudecrate/config.yaml`

```yaml
default_profile: nodejs        # used when nothing else resolves a profile
auto_detect: true              # enable go.mod/package.json detection
editor: code                   # claudecrate edit uses this (else $VISUAL, $EDITOR, vi)
env:                           # injected into every container
  AWS_REGION: us-east-1
mounts:                        # extra volume mounts in every container
  - $HOME/.gitconfig:/home/claude/.gitconfig:ro
claude_args:                   # default args to claude (instead of --dangerously-skip-permissions)
  - --dangerously-skip-permissions
```

### Per-project — `.claudecrate`

Searched for upward from the working directory. First one found wins.

```yaml
profile: nodejs
env:
  NODE_ENV: development
mounts:
  - /var/run/docker.sock:/var/run/docker.sock
claude_args:
  - --dangerously-skip-permissions
  - --print
```

### Merge

`built-in defaults → global → per-project → flags`

`env` merges by key (later wins). `mounts` concatenate. Scalar keys (`profile`,
`editor`, `claude_args`) are replaced wholesale.

## Multi-container profiles

A `profile.yaml` can declare side services. claudecrate generates an
ephemeral compose project and runs `docker compose run --rm claude` so the
side services are reachable from inside the Claude container by service name.

```yaml
# ~/.config/claudecrate/profiles/with-db/profile.yaml
description: Node + Postgres for prototyping
env:
  DATABASE_URL: postgres://app:dev@db:5432/app
services:
  - name: db
    image: postgres:16
    env:
      POSTGRES_USER: app
      POSTGRES_PASSWORD: dev
      POSTGRES_DB: app
```

## Published profile images

A `profile.yaml` can point to a prebuilt image:

```yaml
image: ghcr.io/example/claudecrate-nodejs:latest
```

`run`/`build` pull and use this image instead of building locally. Force a
local build with `--rebuild` or `--no-cache`. The `Dockerfile` is always
required as the source of truth and local fallback.

## Cleanup

```
claudecrate prune                  # remove every claudecrate-managed image
claudecrate prune --keep 7d        # remove images older than 7 days
claudecrate prune --keep 2w --dry-run
```

Images in use by a container are skipped (Docker refuses to remove them);
this is reported, not a failure.

## Doctor

```
claudecrate doctor
```

Reports `PASS`/`WARN`/`FAIL` for: `docker` on PATH, daemon reachable,
`docker compose` v2, writable config/data dirs, and global YAML validity.
Exit code 1 if any `FAIL`.

## Filesystem layout

| Path                                          | Purpose                             |
| --------------------------------------------- | ----------------------------------- |
| `~/.config/claudecrate/config.yaml`           | Global config                       |
| `~/.config/claudecrate/profiles/<name>/`      | User profiles                       |
| `~/.local/share/claudecrate/claude_config/`   | Persistent Claude Code login        |
| `<repo>/.claudecrate`                         | Per-project config                  |

## Build from source

Requires Go 1.23+.

```
git clone https://github.com/ramonoliveiraxyz/claudecrate
cd claudecrate
make build      # produces ./claudecrate
make install    # go install into $GOPATH/bin
```

The result is a single static binary.

### Cutting a release

Releases are built by [GoReleaser](https://goreleaser.com) via GitHub Actions
(`.github/workflows/release.yml`) on any `v*` tag — it cross-compiles for
linux/darwin/windows × amd64/arm64 and publishes the binaries (consumed by the
install scripts above) to GitHub Releases. The version is injected into
`cmd.versionString` at build time.

```sh
git tag v0.1.0 && git push origin v0.1.0   # → triggers the release workflow
goreleaser release --snapshot --clean       # local dry run, no publish
```

## Development

```
make vet test build
./claudecrate run --dry-run        # see what would be executed
```

Test suite covers profile resolution, config merge, command construction,
manifest parsing, and end-to-end CLI behavior via `--dry-run`. No tests
require a live Docker daemon.

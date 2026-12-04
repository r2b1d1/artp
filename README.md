# Github Release Service

An interactive CLI that lists the releases of a GitHub repository, lets you
pick a version, downloads the chosen asset (with progress shown), and then
either saves it to disk or loads it straight into Docker via `docker load`.

## Usage

```
./grs
```

The tool will prompt you for:
1. The repository owner (user or organization).
2. The repository name.
3. A personal access token, only if the repository can't be listed
   anonymously (e.g. it's private). If you've saved a token before, you'll
   be asked for its password to unlock it instead; if that token is no
   longer valid, you'll be asked for a new one. A freshly entered token can
   optionally be saved, encrypted with a password of your choosing, for
   reuse next time (`~/.grs/token.enc`).

It then lists the repository's releases (paginated — arrow keys to move
between pages), lets you pick one, lets you tick one or more assets
(space to tick, `a` for all) if the release has more than one, downloads them
one after another, and asks once whether to just save the files or load them
into Docker. A failed download doesn't stop the rest; failures are listed at
the end.

## Build

```
make
```

Runs the test suite and produces `grs-linux-amd64` and `grs-linux-arm64`
binaries. Use `make test`, `make build`, or `make install` (installs the
binary matching your host architecture to `/usr/bin/grs`) individually.

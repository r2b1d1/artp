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
   anonymously (e.g. it's private). The token is used in memory for that
   run only — it is never written to disk, logged, or stored anywhere.

It then lists the repository's releases (paginated — `n`/`p` to move
between pages), lets you pick one, lets you pick an asset if the release
has more than one, downloads it, and finally asks whether to just save the
file or load it into Docker.

## Build

```
make
```

Produces a `grs` binary for `linux/amd64`.

# Choosing releases, assets and architectures

A `repos` entry is either a plain `owner/name` (the latest release, every asset)
or a map with filters. The filters live in this file, not in the MQTT message,
so whoever can publish to the topic can't widen what gets loaded.

```yaml
repos:
  - owner/simple
  - name: owner/monorepo
    tag: 'service-a-v*'
    assets: ['service-a-{arch}.tar']
    prereleases: false
    platform: host
```

| Option | Meaning |
|---|---|
| `name` | `owner/name`. Required in the map form. |
| `tag` | Only releases whose tag matches this pattern are used. Needed when one repository publishes several things (a monorepo) and GitHub's "latest" may be the wrong one: `artpd` then picks the newest matching release among the 100 most recent. |
| `assets` | Only assets whose file name matches one of these patterns are downloaded. If none match, nothing is loaded and a warning is logged. |
| `prereleases` | `true` also considers prereleases. Drafts are never used. Default `false`. |
| `platform` | Which images to load: `host` (default) loads only images built for this machine, `any` loads whatever the asset holds, or give one such as `linux/arm64`. |

Patterns are simple globs matched against the whole name: `*` matches any
characters (also `/`), `?` matches one, and `{arch}` matches this machine's
architecture under its usual names: `amd64`, `x86_64` or `x64` on Intel/AMD, and
`arm64` or `aarch64` on ARM. Any other use of braces is an error. A misspelled
option or a bad pattern stops `artpd` at startup.

**Several architectures.** If a release has one tarball per architecture, such
as `app-amd64.tar` and `app-arm64.tar`, list `assets: ['app-{arch}.tar']` so the
other one isn't even downloaded. Without a name pattern `artpd` still reads the
architecture recorded inside each tarball and skips images for another one, with
a log line, so two tarballs carrying the same image tag can no longer overwrite
each other. For a single tarball holding several platforms, the engine is asked
to unpack only this machine's; the other platforms stay in the image index, as
with `docker load --platform`.

**Changed behaviour.** `platform: host` is the default for every entry, plain
ones included. If you relied on loading images for another architecture, set
`platform: any`. The machine's architecture is the one `artpd` was built for,
so when `artpd` talks to a Docker engine on another architecture, give the
platform explicitly. An asset that is not a readable tarball (for example a
`.zst` archive, or a checksum file) is skipped with an error that names the
fix; `platform: any` hands it to Docker unchecked.

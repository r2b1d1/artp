# Artp — artifact pull

Get GitHub release assets onto a machine, and into Docker, without clicking
through a browser. Two small programs share the same code:

| Program | What it does |
|---|---|
| **`artp`** | Interactive terminal app. Pick a repository and a release, tick the assets you want, and save them or `docker load` them. |
| **`artpd`** | Daemon. Listens on an MQTT topic and, when a message names an allowed repository, loads the assets of its latest release into Docker. |

A workflow can notify `artpd` itself with the
[publish action](#triggering-from-github-actions). An AI agent can set
the whole chain up for you with the [deployment skill](#set-it-up-with-an-ai-agent).

Both talk to the GitHub releases API, work with public and private
repositories, and are single static Linux binaries.

## Set it up with an AI agent

Deploying with `artpd` touches a config file, a broker, the Docker socket and a
workflow in another repository. The repository ships an agent skill,
[artp-deploy](skills/artp-deploy/SKILL.md), that does it with you:

- checks that your latest release holds images `artpd` can load
- writes `conf.yaml`, a compose file and `.env`, with narrow filters
- adds the workflow that notifies `artpd` when you publish a release
- starts the daemon, checks its health and explains errors in its log
- publishes a test message and removes the trial again, with a throwaway broker if you have none yet

It asks before starting containers, pushing or publishing, and keeps secrets
out of git. It is a plain `SKILL.md` folder: copy `skills/artp-deploy` to where
your agent looks for skills.

| Agent | Copy to | Then |
|---|---|---|
| Claude Code | `~/.claude/skills/` | run `/artp-deploy` |
| OpenAI Codex | `~/.agents/skills/` | ask for the `artp-deploy` skill |

Any other agent can be told to read `SKILL.md` and follow it.

## Install

Download a binary from the [releases page](../../releases) (a `SHA256SUMS` file is attached), or build from source
(Go 1.26 or newer):

```
make            # vet, test, and build dist/<app>-linux-{amd64,arm64}
make install    # install both apps to /usr/local/bin (PREFIX=... to change)
```

Or let Go fetch and build them. The programs are under `cmd/`, so the path
includes it:

```
go install github.com/r2b1d1/artp/cmd/artp@latest
go install github.com/r2b1d1/artp/cmd/artpd@latest
```

They are put in `$(go env GOPATH)/bin`.

To see which version is installed:

```
artp -version
artpd -version
```

## artp (interactive)

```
artp
```

You are asked for:

1. The repository owner and name.
2. A personal access token, only when the repository can't be listed
   anonymously (for example a private one). A token that works can be saved,
   encrypted with a password you choose, to `~/.artp/token.enc`; next time
   you only enter that password.

Then:

- Pick a release (arrow keys, `←`/`→` for pages).
- If it has several assets, tick the ones you want: `space` ticks, `a` ticks
  all, `enter` downloads. With nothing ticked, `enter` takes the highlighted one.
- Choose once whether to **save the files** to the current directory or
  **load them into Docker**; the choice applies to every asset in the batch.
- A failed download doesn't stop the rest. Failures are listed at the end.
- Afterwards you can pick another repository without restarting. `ctrl+c` quits at any point (`q` too, except while typing).

The token is kept in memory only, unless you choose to save it. Saved tokens
use Argon2id to derive an AES-256-GCM key from your password.

## artpd (daemon)

The daemon subscribes to an MQTT topic. Each message is JSON:

```json
{ "repo": "owner/name" }
```

If `owner/name` is in the `repos` allow list, the daemon fetches that
repository's latest release and loads its assets into Docker (so assets are
expected to be `docker save` tarballs, plain or gzip-compressed). Images built
for another CPU architecture than the machine are skipped. Anything else is
logged and ignored. You can narrow which release and assets are used, see
[Choosing releases, assets and architectures](#choosing-releases-assets-and-architectures).

Copy [`examples/artpd.yaml`](examples/artpd.yaml) to
`~/.artp/conf.yaml` (or pass `-config path`), edit it, then run:

```
GITHUB_TOKEN=... artpd
```

`GITHUB_TOKEN` is optional and only needed for private repositories. Prefer a
fine-grained token with read-only access to the repositories in your list.

### Choosing releases, assets and architectures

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

### Securing the broker connection

`artpd` works with an open broker, but anyone who can publish to the topic can
make it download releases of your allowed repositories, so use encryption and a
login whenever the broker is reachable by others. Everything below goes in the
`mqtt:` section of the config file. Pick the setup that matches your broker.

**1. Encrypted connection (broker certificate from a public CA)**

```yaml
mqtt:
  url: 'mqtts://broker.example.com:8883'
  topic: 'artp'
```

Use `mqtts://` (or `ssl://`, `tls://`, `wss://`) and the broker's TLS port,
usually 8883. The broker's certificate and host name are always verified, and
TLS 1.2 or newer is required. Nothing else is needed.

**2. Encrypted connection with your own CA**

If the broker's certificate was signed by a private CA, give `artpd` the CA's
certificate (a PEM file):

```yaml
mqtt:
  url: 'mqtts://broker.internal:8883'
  topic: 'artp'
  tls:
    caFile: '/etc/artp/ca.pem'
```

The CA is added to the system's trusted CAs. If you reach the broker by an
address or name that isn't in its certificate, set `tls.serverName` to the name
the certificate was issued for.

**3. Username and password**

```yaml
mqtt:
  url: 'mqtts://broker.example.com:8883'
  topic: 'artp'
  username: 'artp'
  passwordFile: '/etc/artp/mqtt_password'
```

The password is never read from the config file. Store it in a file only you can
read, without typing it on the command line:

```
read -rs -p 'MQTT password: ' pw && printf '%s' "$pw" > /etc/artp/mqtt_password; unset pw
chmod 600 /etc/artp/mqtt_password
```

Alternatively set the `ARTP_MQTT_PASSWORD` environment variable. If both are
set, the file wins. A trailing newline in the file is ignored. `artpd` refuses
to send a username over an unencrypted connection to a remote broker, so
combine this with setup 1 or 2.

**4. Client certificate (mutual TLS)**

For a broker that requires clients to present a certificate:

```yaml
mqtt:
  url: 'mqtts://broker.internal:8883'
  topic: 'artp'
  tls:
    caFile: '/etc/artp/ca.pem'
    certFile: '/etc/artp/client.pem'
    keyFile: '/etc/artp/client.key'
```

`certFile` and `keyFile` must be given together. Keep the key readable only by
the user that runs `artpd`. Setups 3 and 4 can be combined.

**All options**

| Option | Meaning |
|---|---|
| `url` | `mqtts://`, `ssl://`, `tls://` and `wss://` are encrypted. `tcp://`, `mqtt://` and `ws://` are not, and log a warning. |
| `username` | Login name. |
| `passwordFile` | File holding the password. Otherwise `ARTP_MQTT_PASSWORD` is used. |
| `tls.caFile` | Extra CA certificates to trust (PEM). |
| `tls.certFile`, `tls.keyFile` | Client certificate and key (PEM) for mutual TLS. |
| `tls.serverName` | Name to check the broker's certificate against, if not the URL host. |
| `tls.minVersion` | `'1.2'` (default) or `'1.3'`. |
| `tls.insecureSkipVerify` | Skip checking the broker's certificate. Testing only: it logs a warning at every start and removes the protection against impostor brokers. |

The `tls` options only apply to encrypted URLs. A misspelled option is an error
at startup, not silently ignored. Restricting who may publish to the topic is
the broker's job, using its access control lists.

**If it doesn't connect**

| Message | Cause and fix |
|---|---|
| `certificate signed by unknown authority` | The broker's CA isn't trusted. Set `tls.caFile`. |
| `certificate is valid for X, not Y` | The URL host isn't in the certificate. Use a name from the certificate in the URL, or set `tls.serverName`. |
| `not Authorized` | Wrong username or password, or the broker requires a login and none was configured. |
| `certificate required` | The broker wants a client certificate. Set `tls.certFile` and `tls.keyFile`. |
| `mqtt.username would be sent unencrypted` | Switch the URL to `mqtts://`. |
| `field ... not found in type config.TLS` (or `Mqtt`) | A misspelled option name in the config. |
| `mqtt.username is set but no password was given` (warning) | Set `passwordFile` or `ARTP_MQTT_PASSWORD`. |

### Triggering from GitHub Actions

You don't have to publish the MQTT message by hand. The
[github-action-mqtt-publish](https://github.com/r2b1d1/github-action-mqtt-publish)
action sends it from a workflow, so a repository can tell `artpd` as soon as a
release is published. Add this to the repository that makes the releases:

```yaml
# .github/workflows/notify-artpd.yml
name: Notify artpd
on:
  release:
    types: [published]

jobs:
  notify:
    runs-on: ubuntu-latest
    steps:
      - uses: r2b1d1/github-action-mqtt-publish@v2.0.1
        with:
          protocol: mqtts
          host: broker.example.com
          topic: artp
          message: '{"repo":"${{ github.repository }}"}'
          username: artp
          password: ${{ secrets.MQTT_PASSWORD }}
          ca: ${{ secrets.MQTT_CA }}   # only for a broker with a private CA
```

- The repository must be in `artpd`'s `repos` list, and `topic` must be the
  topic `artpd` subscribes to.
- The broker has to be reachable from GitHub's runners, so give it a public
  name and keep TLS and a login on. `username` and `password` map to
  `mqtt.username` and `mqtt.passwordFile`; `ca` is the PEM text of `tls.caFile`;
  for mutual TLS add `cert` and `key` (`tls.certFile` and `tls.keyFile`). Store
  the password, CA and key as repository secrets.
- For an open broker leave out `protocol`, `username`, `password` and `ca`. The
  action refuses a login over an unencrypted connection, like `artpd` does.
- `artpd` loads the *latest* release, so publish the message after the release
  exists. The `release: published` trigger above does that. If the same workflow
  creates the release, put the notify job after it with `needs:`.
- The step fails if the broker can't be reached or refuses the login, so a
  missed notification is visible in the workflow run. Only the repository name
  is sent; `artpd` fetches the assets itself.

### Docker

```
docker build --build-arg VERSION="$(git describe --tags)" -t artpd .
docker run -d --name artpd \
  -v "$PWD/conf.yaml:/config/conf.yaml:ro" \
  -v /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  -e GITHUB_TOKEN \
  artpd
```

For a broker that needs a password or certificates, mount those files
read-only next to the config and use the paths inside the container in it:

```
docker run -d --name artpd \
  -v "$PWD/conf.yaml:/config/conf.yaml:ro" \
  -v "$PWD/mqtt_password:/run/secrets/mqtt_password:ro" \
  -v "$PWD/ca.pem:/run/secrets/ca.pem:ro" \
  -v /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  -e GITHUB_TOKEN \
  artpd
```

with `passwordFile: '/run/secrets/mqtt_password'` and
`caFile: '/run/secrets/ca.pem'` in `conf.yaml`. The container runs as a
non-root user, so those files must be readable by it (for example mode `0444`).

The image has a health check: it is healthy while the daemon is connected to
the broker and subscribed, and unhealthy while the connection is down. Outside
Docker, `artpd -healthcheck` reports the same through its exit status.

## Limitations

- Release binaries are built for Linux (amd64 and arm64) only. Other platforms
  are untested.
- Only github.com is supported, not GitHub Enterprise Server. Anonymous use is
  subject to GitHub's low API rate limit; use a token for more.
- Assets are held entirely in memory while they are downloaded, saved or loaded,
  so a very large image needs that much free RAM. Downloads can't be resumed
  and checksums aren't verified.
- `artp` saves into the current directory and refuses to overwrite an existing
  file with the same name; that asset is reported as failed.
- `artpd` treats the selected assets as `docker save` tarballs, so other assets
  are logged as errors unless an `assets` filter leaves them out. Without a `tag`
  filter it only looks at GitHub's latest published release; with one it searches
  the 100 most recent releases. It handles one message at a time (a long
  download delays the next message) and doesn't retry failures.
- `artpd` speaks MQTT 3.1.1, not MQTT 5.

## Security notes

- **Docker socket.** Whoever can reach the Docker socket controls the host.
  The daemon needs it to load images, so only run it where that is acceptable.
- **Who can trigger it.** Anyone who can publish to the MQTT topic can make the
  daemon download and load the latest release of an allowed repository. Use a
  broker with TLS and authentication, and keep the allow list short. Only list
  repositories whose releases you trust to contain images.
- **Tokens.** Never put tokens in the config file or on the command line. The
  interactive app never writes one to disk unless you ask it to.
- Asset names from GitHub are reduced to a plain file name before saving, so a
  hostile name can't write outside the current directory.

## Development

```
make test                  # go vet + go test ./...
ARTP_TEST_IMAGE_TAR=image.tar go test ./internal/docker
                           # optional: check loading against a local Docker
                           # engine, with the output of `docker save <image>`
```

Layout: `cmd/artp` (terminal app), `cmd/artpd` (daemon),
`internal/github` (API client), `internal/docker` (image loading),
`internal/config` (daemon config).

## License

MIT, see [LICENSE](LICENSE). The licenses of the third-party modules built into
the binaries are in [THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES), which is also
attached to every release. `make licenses` regenerates it.

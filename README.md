# Artp — artifact pull

Get GitHub release assets onto a machine, and into Docker, without clicking
through a browser. Two small programs share the same code:

| Program | What it does |
|---|---|
| **`artp`** | Interactive terminal app. Pick a repository and a release, tick the assets you want, and save them or `docker load` them. |
| **`artpd`** | Daemon. Listens on an MQTT topic and, when a message names an allowed repository, loads the assets of its latest release into Docker. |

Both talk to the GitHub releases API, work with public and private
repositories, and are single static Linux binaries.

## Install

Download a binary from the [releases page](../../releases) (a `SHA256SUMS` file is attached), or build from source
(Go 1.26 or newer):

```
make            # vet, test, and build dist/<app>-linux-{amd64,arm64}
make install    # install both apps to /usr/local/bin (PREFIX=... to change)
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
repository's latest release and loads every asset into Docker (so assets are
expected to be `docker save` tarballs). Anything else is logged and ignored.

Copy [`examples/artpd.yaml`](examples/artpd.yaml) to
`~/.artp/conf.yaml` (or pass `-config path`), edit it, then run:

```
GITHUB_TOKEN=... artpd
```

`GITHUB_TOKEN` is optional and only needed for private repositories. Prefer a
fine-grained token with read-only access to the repositories in your list.

### Securing the broker connection

- **Encryption.** Use `mqtts://host:8883` (or `ssl://`, `tls://`, `wss://`). The
  broker's certificate and host name are verified against the system roots, and
  TLS 1.2 or newer is required. A plain `tcp://`, `mqtt://` or `ws://` URL works
  but is logged as a warning.
- **Private CA.** Add `tls.caFile` to trust a CA that isn't in the system roots.
  It is added to the system roots, not substituted for them. `tls.serverName`
  verifies the certificate against another name than the one in the URL.
- **Username and password.** Set `mqtt.username`, and give the password through
  `mqtt.passwordFile` (works with Docker secrets) or the `ARTP_MQTT_PASSWORD`
  variable. The password is never read from the config file, and credentials are
  refused over an unencrypted connection unless the broker is on this machine.
- **Mutual TLS.** Set `tls.certFile` and `tls.keyFile` to present a client
  certificate, for brokers that require one.
- **Strictness.** Unknown keys in the config are errors, so a misspelled
  security option can't be ignored silently. `tls.insecureSkipVerify` exists for
  testing only and logs a warning at every start.

Authorization is the broker's job: restrict who may publish to the topic with
the broker's access control lists, since publishing is what triggers a download.

### Docker

```
docker build -t artpd .
docker run -d --name artpd \
  -v "$PWD/conf.yaml:/config/conf.yaml:ro" \
  -v /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(stat -c %g /var/run/docker.sock)" \
  -e GITHUB_TOKEN \
  artpd
```

For a broker that needs a password or certificates, mount them read-only (for
example `-v "$PWD/mqtt_password:/run/secrets/mqtt_password:ro"`) and point
`passwordFile`, `caFile`, `certFile` and `keyFile` at the mounted paths.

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
- `artpd` treats every asset of the latest release as a `docker save` tarball,
  so other assets are logged as load errors. It only looks at the latest
  published release (not drafts or pre-releases), handles one message at a time
  (a long download delays the next message), and doesn't retry failures.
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

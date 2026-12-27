---
name: artp-deploy
description: Set up artpd so a new GitHub release is loaded into Docker on a machine, triggered over MQTT (config, compose file, notify workflow, checks, troubleshooting). Use when the user wants to deploy release images with artp or artpd, or an artpd setup does not work.
---

# Deploy releases with artpd

`artpd` listens on an MQTT topic. A message `{"repo":"owner/name"}` for a repository in its allow list makes it
download that repository's release assets (`docker save` tarballs) and load them into Docker. It only loads
images: it does not start or restart containers. Say this early if the user expects a full deployment.

Documentation: <https://github.com/r2b1d1/artp/tree/main/docs>.

## Rules

- Never print a token or password, put one in a file that git tracks, or pass one on a command line. Let the user
  type secrets into `.env` themselves.
- A broker that others can reach needs TLS and a login. Do not set `tls.insecureSkipVerify`.
- Keep `repos` short and the filters narrow: whoever controls a listed repository's releases controls which images
  are loaded, and the Docker socket gives control of the host.
- Ask before starting containers, changing another repository, pushing, or publishing a message to a real broker.

## 1. Ask

- Which repository makes the releases, and is it private?
- The broker: address, port, topic, TLS (public CA, private CA, client certificate) and login.
- Which machine runs `artpd`, its architecture (`uname -m`) and its free memory (`free -h`).

## 2. Check the release first

```bash
curl -fsS https://api.github.com/repos/OWNER/NAME/releases/latest
```

For a private repository this needs a token; ask the user to check the release page instead. The assets must be
image tarballs from `docker save` (plain or gzip), for this machine's architecture. If there are none, stop and
help the user add them to their release workflow, or nothing will ever load:

```bash
docker save myapp:1.0.0 | gzip > myapp-1.0.0-amd64.tar.gz
```

`artpd` holds each asset entirely in memory while it downloads and loads it: allow at least twice the size of the
largest asset (a 194 MB one took about 400 MB). If the machine has less to spare, say so before going on; releasing
smaller images, one per tarball, helps.

## 3. Write the files

In a new folder, outside any git repository. `conf.yaml` (leave out `username` for a broker without login):

```yaml
repos:
  - name: OWNER/NAME
    assets: ['*-{arch}.tar.gz']

mqtt:
  url: 'mqtts://broker.example.com:8883'
  topic: 'artp'
  username: 'artp'
```

Adjust `assets` to the real file names; `{arch}` matches `amd64`/`x86_64` or `arm64`/`aarch64`. Add `tag` when the
repository releases several things. Unknown keys stop `artpd` at startup. For a private CA add
`tls: { caFile: '/config/ca.pem' }` under `mqtt`, and for mutual TLS `certFile` and `keyFile` too.

`compose.yaml`:

```yaml
services:
  artpd:
    build:
      context: https://github.com/r2b1d1/artp.git#v0.5.0
      args:
        VERSION: v0.5.0
    image: artpd:0.5.0
    restart: unless-stopped
    group_add:
      - "${DOCKER_GID:?set DOCKER_GID in .env}"
    environment:
      GITHUB_TOKEN: ${GITHUB_TOKEN:-}
      ARTP_MQTT_PASSWORD: ${ARTP_MQTT_PASSWORD:-}
    volumes:
      - ./conf.yaml:/config/conf.yaml:ro
      - /var/run/docker.sock:/var/run/docker.sock
```

Add a read-only line under `volumes` for each certificate or key, at the path used in `conf.yaml`.

`.env`, with `DOCKER_GID` set to the output of `stat -c %g /var/run/docker.sock`:

```
DOCKER_GID=999
GITHUB_TOKEN=
ARTP_MQTT_PASSWORD=
```

The container runs as a non-root user, so mounted files need mode `0644`. Protect them with the folder instead:

```bash
chmod 700 . && chmod 644 conf.yaml && chmod 600 .env
```

`GITHUB_TOKEN` is only for private repositories: a fine-grained token, read-only, limited to those repositories.

## 4. Start and check

```bash
docker compose up -d --build
```

```bash
docker compose logs artpd
```

Expect `msg=watching` for each repository, then `msg=connected`. The container turns healthy within a minute:

```bash
docker inspect -f '{{.State.Health.Status}}' "$(docker compose ps -q artpd)"
```

## 5. Notify from the releasing repository

`.github/workflows/notify-artpd.yml`, with the password (and CA) stored as repository secrets:

```yaml
name: Notify artpd
on:
  release:
    types: [published]
permissions: {}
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
```

The broker must be reachable from GitHub's runners. A release created by a workflow with the default
`GITHUB_TOKEN` does not trigger `release: published`: there, add the publish step to the release workflow itself,
in a job that `needs` the one creating the release.

## 6. Test

With the user's agreement, publish `{"repo":"OWNER/NAME"}` to the topic (or run the workflow), then read the log:
`found release`, `downloading`, `image loaded`. Confirm with `docker image ls`.

## Troubleshooting

| Log message | Cause and fix |
|---|---|
| `certificate signed by unknown authority` | Set `tls.caFile` to the broker's CA. |
| `certificate is valid for X, not Y` | Use a name from the certificate, or set `tls.serverName`. |
| `not Authorized` | Wrong login: check `username` and `ARTP_MQTT_PASSWORD`. |
| `mqtt.username would be sent unencrypted` | Use `mqtts://`. |
| `field ... not found` | Misspelled option in `conf.yaml`. |
| `ignoring repository that is not in the allow list` | The message names a repository missing from `repos`. |
| `no release matches` / `no asset matches` | Loosen or correct `tag` or `assets`. |
| `skipping image for another platform` | Release an image for this architecture. |
| `cannot read the image to check its platform` | The asset is not an image tarball: exclude it with `assets`. |
| The container restarts during a download, with no error in the log | Likely out of memory: look for an OOM kill in `journalctl -k` or `docker events --since 1h --filter event=oom`. |
| `loading into docker failed` with `permission denied` | `DOCKER_GID` does not match the socket's group. |
| `failed to get release info` with 404 | Private repository without a valid `GITHUB_TOKEN`, or no release yet. |

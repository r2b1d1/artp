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
  type secrets into `.env` themselves. The one exception is the password of a throwaway test broker that you
  create: generate it straight into the files, without showing it.
- A broker that others can reach needs TLS and a login. Do not set `tls.insecureSkipVerify`.
- Keep `repos` short and the filters narrow: whoever controls a listed repository's releases controls which images
  are loaded, and the Docker socket gives control of the host.
- Ask before starting containers, changing another repository, pushing, or publishing a message to a real broker.

## 1. Ask

- Which repository makes the releases, and is it private?
- The broker: address, port, topic, TLS (public CA, private CA, client certificate) and login. Say now that GitHub's
  runners must be able to reach it, or the notify workflow cannot work. If there is no broker yet and the user only
  wants to try `artpd`, see [test-broker.md](test-broker.md).
- Which machine runs `artpd`, its architecture (`uname -m`) and its free memory (`free -h`). It needs Docker with
  Compose (`docker compose version`).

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

If a release has the same images in several formats, match only one of them (`.tar.gz` or `.tar`). If the user does
not control the releasing repository, there is no notify workflow (step 5): the message is published by hand (step
6) or by the user's own scheduler.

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
chmod 700 . && chmod 644 conf.yaml && chmod 600 .env   # also chmod 644 each mounted certificate and key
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

The workflow publishes the message with
[github-action-mqtt-publish](https://github.com/r2b1d1/github-action-mqtt-publish). Store the password, and for a
private CA or mutual TLS the PEM text of the files, as repository secrets (the user enters them, for example with
`gh secret set MQTT_PASSWORD`, or `gh secret set MQTT_CA < ca.pem`).

Which file to write depends on how releases are made. A release created by a workflow with the default
`GITHUB_TOKEN` does **not** trigger `release: published`.

**Releases made by hand** (or with another token): `.github/workflows/notify-artpd.yml`.
`workflow_dispatch` lets the user resend the message without a new release.

```yaml
name: Notify artpd
on:
  release:
    types: [published]
  workflow_dispatch:
permissions: {}
jobs:
  notify:
    runs-on: ubuntu-latest
    steps:
      - uses: r2b1d1/github-action-mqtt-publish@v2.0.1
        with:
          protocol: mqtts
          host: broker.example.com
          port: 8883
          topic: artp
          message: '{"repo":"${{ github.repository }}"}'
          username: artp
          password: ${{ secrets.MQTT_PASSWORD }}
          # private CA:
          # ca: ${{ secrets.MQTT_CA }}
          # mutual TLS:
          # cert: ${{ secrets.MQTT_CLIENT_CERT }}
          # key: ${{ secrets.MQTT_CLIENT_KEY }}
```

**Releases made by a workflow:** one workflow that builds, releases, then notifies. Here on a `v*` tag, for amd64
(use `runs-on: ubuntu-24.04-arm` and `-arm64` for arm64). If the repository already has a release workflow, add the
tarball and the `notify` job to it instead.

```yaml
name: Release
on:
  push:
    tags: ['v*']
permissions: {}
env:
  IMAGE: myapp
jobs:
  release:
    runs-on: ubuntu-latest
    permissions:
      contents: write
    steps:
      - uses: actions/checkout@v7
      - run: docker build -t "$IMAGE:$GITHUB_REF_NAME" .
      - run: docker save "$IMAGE:$GITHUB_REF_NAME" | gzip > "$IMAGE-$GITHUB_REF_NAME-amd64.tar.gz"
      - run: gh release create "$GITHUB_REF_NAME" ./*.tar.gz --generate-notes
        env:
          GH_TOKEN: ${{ github.token }}
  notify:
    needs: release
    runs-on: ubuntu-latest
    steps:
      - uses: r2b1d1/github-action-mqtt-publish@v2.0.1
        with:
          protocol: mqtts
          host: broker.example.com
          port: 8883
          topic: artp
          message: '{"repo":"${{ github.repository }}"}'
          username: artp
          password: ${{ secrets.MQTT_PASSWORD }}
          # ca, cert, key: as in the file above
```

## 6. Test

Before the first message, note the images already there, so that step 7 can remove only the new ones:

```bash
docker image ls --format '{{.Repository}}:{{.Tag}}' | sort > images-before.txt
```

With the user's agreement, run the workflow, or publish by hand from the `artpd` folder. Never use
`mosquitto_pub -P`: put the options in a file. For a private CA replace `--tls-use-os-certs` with
`--cafile /client/ca.pem` and copy the CA to `pub/ca.pem`.

```bash
(umask 077; mkdir -p pub; {
  printf -- '-h broker.example.com\n-p 8883\n--tls-use-os-certs\n-u artp\n'
  printf -- '-P %s\n' "$(sed -n 's/^ARTP_MQTT_PASSWORD=//p' .env)"
} > pub/mosquitto_pub)
```

```bash
docker run --rm -v "$PWD/pub:/client:ro" -e XDG_CONFIG_HOME=/client eclipse-mosquitto:2.0.23 \
  mosquitto_pub -t artp -q 1 -m '{"repo":"OWNER/NAME"}'
```

Then read the log: `found release`, `downloading`, `image loaded`. Confirm with `docker image ls`. Delete `pub`
afterwards.

## 7. Remove (when the user asks)

`docker compose down` in the folder. To remove the loaded images too, show the user this list first, because it
also holds any other image added since step 6, then `docker image rm` the ones they confirm:

```bash
docker image ls --format '{{.Repository}}:{{.Tag}}' | sort | comm -13 images-before.txt -
```

The folder holds secrets: delete it last, or ask the user to.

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

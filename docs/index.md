# Artp — artifact pull

Get GitHub release assets onto a machine, and into Docker, without clicking
through a browser. Two small programs share the same code:

| Program | What it does |
|---|---|
| **`artp`** | Interactive terminal app. Pick a repository and a release, tick the assets you want, and save them or `docker load` them. |
| **`artpd`** | Daemon. Listens on an MQTT topic and, when a message names an allowed repository, loads the assets of its latest release into Docker. |

A workflow can notify `artpd` itself with the
[publish action](github-actions.md).

Both talk to the GitHub releases API, work with public and private
repositories, and are single static Linux binaries.

## Where to start

- [Install](install.md) the two programs.
- [Use `artp`](artp.md) to pick assets in a terminal.
- [Run `artpd`](artpd.md) to load releases into Docker when an MQTT message arrives.
- [Let an AI agent set it up](artpd.md#let-an-agent-set-it-up) with the deployment skill.

# artpd (daemon)

The daemon subscribes to an MQTT topic. Each message is JSON:

```json
{ "repo": "owner/name" }
```

If `owner/name` is in the `repos` allow list, the daemon fetches that
repository's latest release and loads its assets into Docker (so assets are
expected to be `docker save` tarballs, plain or gzip-compressed). Images built
for another CPU architecture than the machine are skipped. Anything else is
logged and ignored. You can narrow which release and assets are used, see
[Choosing releases, assets and architectures](filtering.md).

Copy [`examples/artpd.yaml`](https://github.com/r2b1d1/artp/blob/main/examples/artpd.yaml) to
`~/.artp/conf.yaml` (or pass `-config path`), edit it, then run:

```
GITHUB_TOKEN=... artpd
```

`GITHUB_TOKEN` is optional and only needed for private repositories. Prefer a
fine-grained token with read-only access to the repositories in your list.

## Let an agent set it up

The repository has an agent skill, [artp-deploy](https://github.com/r2b1d1/artp/blob/main/skills/artp-deploy/SKILL.md),
that writes the config and compose file, adds the notify workflow and checks the result. It is a plain `SKILL.md`
folder; copy `skills/artp-deploy` to where your agent looks for skills:

| Agent | Copy to | Then |
|---|---|---|
| Claude Code | `~/.claude/skills/` | run `/artp-deploy` |
| OpenAI Codex | `~/.agents/skills/` | ask for the `artp-deploy` skill |

Any other agent can be told to read `SKILL.md` and follow it.

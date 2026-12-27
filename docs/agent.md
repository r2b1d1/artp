# Set it up with an AI agent

Deploying with `artpd` touches a config file, a broker, the Docker socket and a
workflow in another repository. The repository ships an agent skill,
[artp-deploy](https://github.com/r2b1d1/artp/blob/main/skills/artp-deploy/SKILL.md), that does it with you:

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

# Triggering from GitHub Actions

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

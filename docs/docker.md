# Docker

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

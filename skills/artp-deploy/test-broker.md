# A throwaway broker for trying artpd

For a local trial only, on the machine that runs `artpd`. GitHub cannot reach it, so publish by hand. Ask before
starting it. It has TLS with a private CA (30 days) and a login, and publishes no port: only containers on the
Docker network `artp-test` can connect.

## Broker

Run in the trial folder (outside any git repository). It creates `broker/` and `artpd/`, and writes the generated
password without showing it.

```bash
(
set -eu
mkdir -p broker artpd; chmod 700 broker artpd
cd broker
openssl req -x509 -newkey rsa:2048 -nodes -days 30 -subj '/CN=artp test CA' -keyout ca.key -out ca.pem 2>/dev/null
openssl req -newkey rsa:2048 -nodes -subj '/CN=broker' -keyout server.key -out server.csr 2>/dev/null
printf 'subjectAltName=DNS:broker\nextendedKeyUsage=serverAuth\n' > san.ext
openssl x509 -req -in server.csr -CA ca.pem -CAkey ca.key -CAcreateserial -days 30 -extfile san.ext -out server.pem 2>/dev/null
rm server.csr san.ext
PASS=$(openssl rand -hex 24)
printf 'artp:%s\n' "$PASS" > passwd
docker run --rm --user "$(id -u):$(id -g)" -v "$PWD:/w" eclipse-mosquitto:2.0.23 mosquitto_passwd -U /w/passwd
printf -- '-h broker\n-p 8883\n--cafile /client/ca.pem\n-u artp\n-P %s\n' "$PASS" > client.conf
cat > mosquitto.conf <<'CONF'
listener 8883
certfile /mosquitto/config/server.pem
keyfile /mosquitto/config/server.key
allow_anonymous false
password_file /mosquitto/config/passwd
CONF
cat > compose.yaml <<'YAML'
services:
  broker:
    image: eclipse-mosquitto:2.0.23
    user: "1883:1883"
    volumes:
      - ./mosquitto.conf:/mosquitto/config/mosquitto.conf:ro
      - ./server.pem:/mosquitto/config/server.pem:ro
      - ./server.key:/mosquitto/config/server.key:ro
      - ./passwd:/mosquitto/config/passwd:ro
      - ./client.conf:/client/mosquitto_pub:ro
      - ./ca.pem:/client/ca.pem:ro
    networks: [artp]
networks:
  artp:
    name: artp-test
YAML
chmod 644 mosquitto.conf server.pem server.key passwd ca.pem client.conf compose.yaml; chmod 600 ca.key
cp ca.pem ../artpd/
(umask 077; printf 'DOCKER_GID=%s\nGITHUB_TOKEN=\nARTP_MQTT_PASSWORD=%s\n' "$(stat -c %g /var/run/docker.sock)" "$PASS" > ../artpd/.env)
docker compose up -d
)
```

Mosquitto warns about the owner and mode of `passwd`. That is expected with 2.0.23.

## artpd

Write `conf.yaml` and `compose.yaml` in `artpd/` as in step 3 of the skill (`.env` is already there), with these
changes. In `conf.yaml`:

```yaml
mqtt:
  url: 'mqtts://broker:8883'
  topic: 'artp'
  username: 'artp'
  tls: { caFile: '/config/ca.pem' }
```

In `compose.yaml`, under the `artpd` service add `- ./ca.pem:/config/ca.pem:ro` to `volumes` and add
`networks: [artp]`, then at the top level:

```yaml
networks:
  artp:
    name: artp-test
    external: true
```

## Publish and remove

From the trial folder, after noting the existing images (step 6):

```bash
(cd broker && docker compose exec -T -e XDG_CONFIG_HOME=/client broker mosquitto_pub -t artp -q 1 -m '{"repo":"OWNER/NAME"}')
```

To remove, run `docker compose down` in `artpd/` first, then in `broker/`.

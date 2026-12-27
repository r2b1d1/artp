# Securing the broker connection

`artpd` works with an open broker, but anyone who can publish to the topic can
make it download releases of your allowed repositories, so use encryption and a
login whenever the broker is reachable by others. Everything below goes in the
`mqtt:` section of the config file. Pick the setup that matches your broker.

## 1. Encrypted connection (broker certificate from a public CA)

```yaml
mqtt:
  url: 'mqtts://broker.example.com:8883'
  topic: 'artp'
```

Use `mqtts://` (or `ssl://`, `tls://`, `wss://`) and the broker's TLS port,
usually 8883. The broker's certificate and host name are always verified, and
TLS 1.2 or newer is required. Nothing else is needed.

## 2. Encrypted connection with your own CA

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

## 3. Username and password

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

## 4. Client certificate (mutual TLS)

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

## All options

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

## If it doesn't connect

| Message | Cause and fix |
|---|---|
| `certificate signed by unknown authority` | The broker's CA isn't trusted. Set `tls.caFile`. |
| `certificate is valid for X, not Y` | The URL host isn't in the certificate. Use a name from the certificate in the URL, or set `tls.serverName`. |
| `not Authorized` | Wrong username or password, or the broker requires a login and none was configured. |
| `certificate required` | The broker wants a client certificate. Set `tls.certFile` and `tls.keyFile`. |
| `mqtt.username would be sent unencrypted` | Switch the URL to `mqtts://`. |
| `field ... not found in type config.TLS` (or `Mqtt`) | A misspelled option name in the config. |
| `mqtt.username is set but no password was given` (warning) | Set `passwordFile` or `ARTP_MQTT_PASSWORD`. |

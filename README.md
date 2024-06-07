# Github Release Service
This tool connects to a MQTT broker and waits from messages to trigger the
download of the release assets (docker tar images) and then loads them
into Docker.

The MQTT messages should contain a JSON string containing repository name.
```json
{
  "repo": "owner/name"
}
```

## Usage
A yaml configuration file should be added to $HOME/.grs/conf.yaml

Example configuration file
```yaml
logging:
  level: 4 # logging level 0..4
  file: '/tmp/grs.log' # logging file path
  maxSize: 20 # in megabytes
  maxBackups: 3 # maximum number of backups after which oldest file should be deleted
  maxAge: 30 # in days
  compress: true # compress to tar.gz

# list of repositories to accept download from
repos:
  - owner1/name1
  - owner1/name2
  - owner2/name1

mqtt:
  url: 'mqtts://broker.hivemq.com:8883'
  topic: 'github-release'
```

For private repositories a [github personal access token][PAT] is needed and should be
exported as GITHUB_TOKEN.

[PAT]: <https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens>

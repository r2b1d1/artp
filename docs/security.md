# Security and limitations

## Security notes

- **Docker socket.** Whoever can reach the Docker socket controls the host.
  The daemon needs it to load images, so only run it where that is acceptable.
- **Who can trigger it.** Anyone who can publish to the MQTT topic can make the
  daemon download and load the latest release of an allowed repository. Use a
  broker with TLS and authentication, and keep the allow list short. Only list
  repositories whose releases you trust to contain images.
- **Tokens.** Never put tokens in the config file or on the command line. The
  interactive app never writes one to disk unless you ask it to.
- Asset names from GitHub are reduced to a plain file name before saving, so a
  hostile name can't write outside the current directory.

## Limitations

- Release binaries are built for Linux (amd64 and arm64) only. Other platforms
  are untested.
- Only github.com is supported, not GitHub Enterprise Server. Anonymous use is
  subject to GitHub's low API rate limit; use a token for more.
- Assets are held entirely in memory while they are downloaded, saved or loaded,
  so a very large image needs that much free RAM. Downloads can't be resumed
  and checksums aren't verified.
- `artp` saves into the current directory and refuses to overwrite an existing
  file with the same name; that asset is reported as failed.
- `artpd` treats the selected assets as `docker save` tarballs, so other assets
  are logged as errors unless an `assets` filter leaves them out. Without a `tag`
  filter it only looks at GitHub's latest published release; with one it searches
  the 100 most recent releases. It handles one message at a time (a long
  download delays the next message) and doesn't retry failures.
- `artpd` speaks MQTT 3.1.1, not MQTT 5.

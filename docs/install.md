# Install

Download a binary from the [releases page](https://github.com/r2b1d1/artp/releases) (a `SHA256SUMS` file is attached), or build from source
(Go 1.26 or newer):

```
make            # vet, test, and build dist/<app>-linux-{amd64,arm64}
make install    # install both apps to /usr/local/bin (PREFIX=... to change)
```

# Install

Download a binary from the [releases page](https://github.com/r2b1d1/artp/releases) (a `SHA256SUMS` file is attached), or build from source
(Go 1.26 or newer):

```
make            # vet, test, and build dist/<app>-linux-{amd64,arm64}
make install    # install both apps to /usr/local/bin (PREFIX=... to change)
```

Or let Go fetch and build them. The programs are under `cmd/`, so the path
includes it:

```
go install github.com/r2b1d1/artp/cmd/artp@latest
go install github.com/r2b1d1/artp/cmd/artpd@latest
```

They are put in `$(go env GOPATH)/bin`.

To see which version is installed:

```
artp -version
artpd -version
```

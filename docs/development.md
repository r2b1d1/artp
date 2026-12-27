# Development

```
make test                  # go vet + go test ./...
ARTP_TEST_IMAGE_TAR=image.tar go test ./internal/docker
                           # optional: check loading against a local Docker
                           # engine, with the output of `docker save <image>`
```

Layout: `cmd/artp` (terminal app), `cmd/artpd` (daemon),
`internal/github` (API client), `internal/docker` (image loading),
`internal/config` (daemon config).

## License

MIT, see [LICENSE](https://github.com/r2b1d1/artp/blob/main/LICENSE). The licenses of the third-party modules built into
the binaries are in [THIRD_PARTY_LICENSES](https://github.com/r2b1d1/artp/blob/main/THIRD_PARTY_LICENSES), which is also
attached to every release. `make licenses` regenerates it.

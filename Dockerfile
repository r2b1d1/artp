# Image for the daemon (artpd). Mount a config file at /config/conf.yaml and the
# Docker socket the daemon should load images into.
FROM golang:1.26-alpine@sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# The build context has no git checkout, so the version is passed in.
ARG VERSION=""
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X github.com/r2b1d1/artp/internal/version.Version=${VERSION}" -o /out/artpd ./cmd/artpd

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/artpd /usr/local/bin/artpd
USER nonroot
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
  CMD ["/usr/local/bin/artpd", "-healthcheck"]
ENTRYPOINT ["/usr/local/bin/artpd"]
CMD ["-config", "/config/conf.yaml"]

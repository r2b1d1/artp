# Image for the daemon (grsd). Mount a config file at /config/conf.yaml and the
# Docker socket the daemon should load images into.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/grsd ./cmd/grsd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/grsd /usr/local/bin/grsd
USER nonroot
ENTRYPOINT ["/usr/local/bin/grsd"]
CMD ["-config", "/config/conf.yaml"]

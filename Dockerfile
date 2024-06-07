FROM golang:1.22.4-alpine

WORKDIR /grs
COPY . /grs
RUN apk update && apk add --no-cache make
RUN make
RUN make install
WORKDIR /
RUN rm -rf /grs
RUN mkdir ~/.grs

CMD ["/usr/bin/grs"]

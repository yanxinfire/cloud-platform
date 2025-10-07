FROM golang:1.19.3-buster AS builder

COPY . /app
WORKDIR /app

RUN make build

FROM busybox:1.31.0-glibc

COPY --from=builder /app/bin/cloud-platform* /app/cloud-platform

EXPOSE 8090

WORKDIR /app
ENTRYPOINT ["./cloud-platform"]

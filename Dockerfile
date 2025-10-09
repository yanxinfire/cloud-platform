FROM golang:1.25.1 AS builder

COPY . /app
WORKDIR /app

RUN make build

FROM busybox:stable-uclibc

COPY --from=builder /app/bin/cloud-platform* /app/cloud-platform

EXPOSE 8090

WORKDIR /app
ENTRYPOINT ["./cloud-platform"]

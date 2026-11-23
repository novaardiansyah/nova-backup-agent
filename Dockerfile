FROM golang:1.23-bookworm AS builder

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/nova-backups-agent ./cmd/agent

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl tzdata \
    && curl -fsSL https://www.rarlab.com/rar/rarlinux-x64-701.tar.gz -o /tmp/rar.tar.gz \
    && tar -xzf /tmp/rar.tar.gz -C /tmp \
    && install -m 0755 /tmp/rar/rar /usr/local/bin/rar \
    && rm -rf /tmp/rar /tmp/rar.tar.gz /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /out/nova-backups-agent /usr/local/bin/nova-backups-agent

ENTRYPOINT ["/usr/local/bin/nova-backups-agent"]

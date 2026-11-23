FROM golang:1.23-alpine AS builder

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/nova-backups-agent ./cmd/agent

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata rar || apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /out/nova-backups-agent /usr/local/bin/nova-backups-agent

ENTRYPOINT ["/usr/local/bin/nova-backups-agent"]

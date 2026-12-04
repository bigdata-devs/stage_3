# syntax=docker/dockerfile:1
# One Dockerfile builds every deployable process: the SERVICE build argument names a
# directory under cmd/ (worker, the default, or control). Every application role
# (ingestion, indexing, search) runs from the worker image, chosen with -roles.

FROM golang:1.25-alpine AS builder
ARG SERVICE=worker
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/boogle ./cmd/${SERVICE}

FROM alpine:3.21
RUN apk add --no-cache ca-certificates \
    && adduser -D -H -u 10001 boogle \
    && mkdir -p /data/datalake /data/control \
    && chown -R boogle:boogle /data
COPY --from=builder /out/boogle /usr/local/bin/boogle
COPY --from=builder /src/corpus/expected /usr/share/boogle/expected
COPY --from=builder /src/corpus/workload.json /usr/share/boogle/workload.json
USER boogle
ENTRYPOINT ["/usr/local/bin/boogle"]

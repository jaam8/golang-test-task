# syntax=docker/dockerfile:1.4
FROM golang:alpine AS builder

WORKDIR /build

COPY go.* .

ENV GOPROXY=https://goproxy.io,direct

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

COPY . .
COPY .env .env

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go build -o app cmd/main.go

FROM alpine:latest AS runner

WORKDIR /app

COPY --from=builder /build/.env .env
COPY --from=builder /build/app .

ENTRYPOINT ["./app"]

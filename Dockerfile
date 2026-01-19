# syntax=docker/dockerfile:1.4

FROM golang:1.25-alpine AS builder

WORKDIR /app_handler

RUN apk add --no-cache git curl

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o app_handler ./cmd/main.go

FROM alpine:latest

RUN apk add --no-cache bash && \
    rm -rf /var/cache/apk/* /tmp/*

WORKDIR /app_handler

COPY --from=builder /app_handler .
COPY ./docs /app_handler/docs

CMD ["./app_handler"]
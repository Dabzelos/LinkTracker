FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o scrapper ./cmd/scrapper

FROM alpine:3.18

WORKDIR /app
COPY --from=builder /app/scrapper /app/scrapper
COPY config.yaml /app/config.yaml

ENTRYPOINT ["/app/scrapper"]

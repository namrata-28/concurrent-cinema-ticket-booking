FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /cinema ./cmd

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /cinema /cinema
COPY --from=builder /app/static /static
WORKDIR /
EXPOSE 8080
ENTRYPOINT ["/cinema"]

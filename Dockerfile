FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /location-tracker -ldflags "-s -w" ./cmd/server/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /location-tracker .

EXPOSE 8080

ENTRYPOINT ["/app/location-tracker"]
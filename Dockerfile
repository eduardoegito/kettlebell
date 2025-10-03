# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN apk add --no-cache git && go mod download
RUN CGO_ENABLED=0 go build -o /kettlebell ./cmd/server

# Runtime stage
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /kettlebell .
EXPOSE 8080
ENTRYPOINT ["./kettlebell"]

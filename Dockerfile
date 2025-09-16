# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o helloservice main.go

# Final stage
FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/helloservice .
EXPOSE 8080
CMD ["./hello-service"]

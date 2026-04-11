# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY .env.example .env

# Install build dependencies
RUN apk add --no-cache git

# Copy go.mod and go.sum first to leverage Docker cache
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/server/main.go

# Stage 2: Runtime
FROM alpine:latest

WORKDIR /root/

# Copy only the compiled binary from the builder stage
COPY --from=builder /app/main .
COPY --from=builder /app/.env .

# Expose the application port
EXPOSE 8080

# Command to run the executable
CMD ["./main"]
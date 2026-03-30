# Stage 1: Build
FROM golang:1.22 AS builder

WORKDIR /app
COPY . .

# Build a statically linked binary
RUN go mod init calculator || true
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o myapp .

# Stage 2: Run
FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/myapp .

# Ensure binary is executable
RUN chmod +x myapp

CMD ["./myapp"]

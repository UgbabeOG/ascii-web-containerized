# Multi-stage Dockerfile for building and running the ASCII Web application
# Stage 1: Builder - Compiles the Go application
FROM golang:1.26-alpine AS builder

# Set working directory in builder stage
WORKDIR /app

# Copy go.mod file and download dependencies
COPY go.mod ./
RUN go mod download

# Copy entire source code
COPY . .

# Build the application with CGO disabled for portability across Alpine systems
# GOOS=linux ensures Linux binary compilation
RUN CGO_ENABLED=0 GOOS=linux go build -o /ascii-web-server .

# Stage 2: Runner - Minimal runtime image
# Uses Alpine Linux for small image size
FROM alpine:3.19 AS runner

# Set working directory in runner stage
WORKDIR /app

# Copy only the compiled binary from builder stage
COPY --from=builder /ascii-web-server .

# Copy static files (CSS, JavaScript) needed by the web server
COPY --from=builder /app/static ./static

# Copy HTML templates used for rendering web pages
COPY --from=builder /app/templates ./templates

# Copy banner files used for ASCII art generation
COPY --from=builder /app/banners ./banners

# Expose port 8080 for incoming HTTP traffic
EXPOSE 8080

# Start the ASCII web server
CMD ["./ascii-web-server"]

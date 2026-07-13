FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /ascii-web-server .
FROM alpine:3.19 AS runner
WORKDIR /app
COPY --from=builder /ascii-web-server .
COPY --from=builder /app/static ./static
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/banners ./banners
EXPOSE 8080
CMD ["./ascii-web-server"]
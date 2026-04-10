# Stage 1: Build Go application
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install git for fetching dependencies
RUN apk add --no-cache git gcc musl-dev

# Copy go mod files
COPY go.mod go.sum ./
ENV GOPROXY=direct
ENV GOSUMDB=off
RUN go mod download

# Copy source code
COPY . .

# Generate Swagger documentation
RUN go install github.com/swaggo/swag/cmd/swag@latest
RUN swag init -g cmd/api/main.go

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

# Stage 2: Final image with Nginx
FROM alpine:3.19

# Install required packages
RUN apk add --no-cache \
    nginx \
    sqlite \
    supervisor \
    openssl \
    ca-certificates

# Create necessary directories
RUN mkdir -p /app/migrations /etc/nginx/certs /var/log/nginx

# Copy Go binary from builder
COPY --from=builder /app/main /app/main

# Copy migrations
COPY --from=builder /app/migrations /app/migrations

# Copy Nginx configuration
COPY nginx/nginx.conf /etc/nginx/nginx.conf

# Create supervisor configuration
COPY nginx/supervisord.conf /etc/supervisord.conf

# Create entrypoint script
COPY nginx/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

# Generate self-signed SSL certificate
RUN openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
    -keyout /etc/nginx/certs/server.key \
    -out /etc/nginx/certs/server.crt \
    -subj "/C=RU/ST=Moscow/L=Moscow/O=TransportPay/CN=localhost"

# Expose port 8888
EXPOSE 8888

# Set working directory
WORKDIR /app

# Set environment variables
ENV DB_PATH=/app/transport_pay.db
ENV MIGRATIONS_DIR=/app/migrations
ENV JWT_SECRET=your-secret-key-change-in-production

# Use supervisord to run both Nginx and Go app
CMD ["/entrypoint.sh"]

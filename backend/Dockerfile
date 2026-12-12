# ----------- Build stage -----------
FROM golang:latest AS build

WORKDIR /app

# Copy Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . ./

# Build binary
RUN CGO_ENABLED=1 go build -o app ./cmd

# ----------- Runtime stage -----------
FROM debian:bookworm-slim

WORKDIR /app

# Install runtime dependencies
RUN apt-get update && apt-get install -y ca-certificates curl sqlite3 && rm -rf /var/lib/apt/lists/*

# Copy binary (schema migrations are embedded in it and applied on startup)
COPY --from=build /app/app .

# Create data directory for SQLite
RUN mkdir -p /data

# Environment defaults
ENV DB_PATH=/data/nerdy_link_manager.db
ENV PORT=8080

# Expose port
EXPOSE 8080

CMD ./app

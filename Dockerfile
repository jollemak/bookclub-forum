FROM golang:1.24-alpine

WORKDIR /app

# Install SQLite and build dependencies
RUN apk update && \
    apk add --no-cache \
    gcc \
    musl-dev \
    sqlite \
    sqlite-dev \
    build-base

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the source code
COPY . .

# Create static directory
RUN mkdir -p /app/static && touch /app/static/favicon.ico

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -o /usr/local/bin/main .

# Expose port 8080
EXPOSE 8080

# Run the application
CMD ["/usr/local/bin/main"]
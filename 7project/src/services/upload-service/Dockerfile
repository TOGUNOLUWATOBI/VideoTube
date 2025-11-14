# Use official Golang image as builder
FROM golang:1.24-alpine AS builder

# Set working directory
WORKDIR /app

# Install dependencies for building
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# CRITICAL STEP: Generate the Swagger docs
RUN go install github.com/swaggo/swag/cmd/swag@latest
RUN go generate ./...

# Build the application with simpler flags to avoid compiler crashes
RUN CGO_ENABLED=0 go build -o main .

# Use alpine for final image
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Set working directory
WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/main .

# (Optional) If you have a .env file or a config folder, copy it too
# COPY .env .

# Expose port
EXPOSE 8082

# Run the application
CMD ["./main"]

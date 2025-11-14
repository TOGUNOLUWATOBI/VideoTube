# # syntax=docker/dockerfile:1
# FROM golang:1.24-alpine AS builder
# WORKDIR /app
# COPY go.mod go.sum ./
# RUN go mod download
# COPY . .
# RUN go build -o auth-service ./main.go

# FROM golang:1.24-alpine
# WORKDIR /app
# COPY --from=builder /app/auth-service ./auth-service
# COPY .env .env
# EXPOSE 8081
# CMD ["./auth-service"]



# Stage 1: The Builder
# This stage builds the Go application
FROM golang:1.24-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

ENV CGO_ENABLED=0

# Copy module files and download dependencies
# This is done first to leverage Docker's layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of your application's source code
COPY . .

# CRITICAL STEP: Generate the Swagger docs
# This runs `swag init` inside the container's build environment
RUN go install github.com/swaggo/swag/cmd/swag@latest
RUN go generate ./...

# Build the Go application. The binary will be statically linked.
# This compiles the generated docs into your final executable
RUN go build -o /app/main ./main.go


# Stage 2: The Final Image
# This stage creates the final, lightweight image
FROM alpine:latest

# Set the working directory
WORKDIR /app

# Copy ONLY the compiled binary from the builder stage
COPY --from=builder /app/main .

# (Optional) If you have a .env file or a config folder, copy it too
# COPY .env .

# Expose the port your app runs on
EXPOSE 8081

# The command to run your application
CMD ["./main"]
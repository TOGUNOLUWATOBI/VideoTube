FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o discord-service main.go

EXPOSE 18080
CMD ["./discord-service"]

# Use the official Golang image as the base image
FROM golang:1.22-alpine AS builder

# Set the current working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum files and download dependencies
COPY go.mod ./go.mod
COPY go.sum ./go.sum
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the application
# CGO_ENABLED=0 is important for static binaries
# -ldflags "-s -w" reduces the binary size
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o gin_online_mall .

# Start a new, smaller image for the final executable
FROM alpine:latest

# Set the current working directory inside the container
WORKDIR /root/

# Copy the compiled application from the builder stage
COPY --from=builder /app/gin_online_mall .

# Copy the config directory
COPY --from=builder /app/config ./config

# Expose the port the application runs on
EXPOSE 9596

# Command to run the executable
CMD ["./gin_online_mall"]
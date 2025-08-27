# Build Stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum first to cache dependencies
COPY go.mod .
COPY go.sum .
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the application
# CGO_ENABLED=0 is important for static binaries, which are easier to run in minimal images
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o csv2excel .

# Run Stage
FROM alpine:latest

WORKDIR /root/

# Copy the compiled executable from the build stage
COPY --from=builder /app/csv2excel .

# Expose any ports if necessary (not applicable for this CLI tool)
# EXPOSE 8080

# Define the entry point for the container
CMD ["./csv2excel"]

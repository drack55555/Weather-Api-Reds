# --- Stage 1: The Build Stage ---
# Start with the official Go image. This is our temporary "workshop".
FROM golang:1.24-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy the dependency files first
COPY go.mod go.sum ./

# Download all the dependencies
RUN go mod download

# Copy the rest of our application's source code
COPY . .

# Build the Go application into a single, static binary.
# CGO_ENABLED=0 and GOOS=linux create a lightweight binary that can run on any Linux system.
RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./main.go


# --- Stage 2: The Production Stage ---
# Start with a tiny, clean base image. This is our final "shipping container".
FROM alpine:latest

# Set the working directory
WORKDIR /root/

# Copy ONLY the compiled binary from the "builder" stage.
# No source code or build tools are included in our final container. This is secure and small.
COPY --from=builder /server .

# Tell Docker that our application listens on port 8080
EXPOSE 8080

# The command that will be run when the container starts
CMD ["./server"]
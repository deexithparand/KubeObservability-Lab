# Stage 1: Build the Go binary
# We use a full Go image just to compile — nothing else runs here
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy dependency files first so Docker can cache this layer
COPY go.mod go.sum ./
RUN go mod download

# Now copy source and build a static binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Stage 2: Tiny final image
# We only copy the compiled binary into a scratch image — no Go toolchain, no shell
FROM alpine:3.19

WORKDIR /app
COPY --from=builder /app/server .

EXPOSE 8080
CMD ["./server"]

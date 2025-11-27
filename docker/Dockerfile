# docker/Dockerfile

# -------------------------
# Build stage
# -------------------------
FROM golang:1.25 AS builder

WORKDIR /app

# Copy go.mod and go.sum and download deps first (cacheable)
COPY go.mod go.sum ./
RUN go mod download

# Copy rest of the project
COPY . .

# Build a static linux binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-s -w" -o server ./main.go

# -------------------------
# Runtime stage
# -------------------------
FROM alpine:3.18

WORKDIR /app

# copy the statically built binary
COPY --from=builder /app/server .

ENV PORT=8080

EXPOSE 8080

CMD ["./server"]

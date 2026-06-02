# Stage 1: Build
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o linkvault ./cmd/api

# Stage 2: Run (scratch = zero OS footprint)
FROM gcr.io/distroless/static-debian12
COPY --from=builder /app/linkvault /linkvault
EXPOSE 8080
ENTRYPOINT ["/linkvault"]
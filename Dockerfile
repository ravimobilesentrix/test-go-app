# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install build dependencies if needed
# RUN apk add --no-cache git

# Copy files and build
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o webhook .

# Final stage
FROM gcr.io/distroless/static-debian12

WORKDIR /

COPY --from=builder /app/webhook /webhook

EXPOSE 8088

# Run the binary
ENTRYPOINT ["/webhook"]

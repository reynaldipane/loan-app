# Use official Go image
FROM golang:1.23.4-alpine AS builder

# Install dependencies
RUN apk add --no-cache git

# Set working dir inside container
WORKDIR /app


COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /loan-app ./cmd/api

# Final runtime image
FROM alpine:3.18

WORKDIR /root/

COPY --from=builder /loan-app .

EXPOSE 3000

# Run the binary
CMD ["./loan-app"]

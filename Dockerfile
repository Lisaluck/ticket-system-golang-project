# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o ticket-system .

# Runtime stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates

WORKDIR /app

RUN mkdir -p /app/data

COPY --from=builder /app/ticket-system .

ENV PORT=8080
ENV DB_PATH=/app/data/tickets.db

EXPOSE 8080

CMD ["./ticket-system"]

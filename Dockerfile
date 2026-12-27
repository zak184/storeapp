# Stage 1: Compile binary Go
FROM golang:1.23-alpine AS builder
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/api

# Stage 2: Image runtime yang kecil
FROM alpine:3.20
WORKDIR /app

COPY --from=builder /app/server .

ENV PORT=8080
EXPOSE 8080

CMD ["./server"]
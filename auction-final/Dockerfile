FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/auction ./cmd/auction/main.go

# Imagem final mínima
FROM alpine:3.18

WORKDIR /app

# Certificados SSL necessários para conexão TLS com MongoDB
RUN apk --no-cache add ca-certificates tzdata

COPY --from=builder /app/auction .
COPY --from=builder /app/cmd/auction/.env ./cmd/auction/.env

EXPOSE 8080

ENTRYPOINT ["/app/auction"]

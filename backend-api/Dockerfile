# Stage 1: Builder
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

# Copiar go.mod e go.sum primeiro (cache de dependências)
COPY go.mod go.sum ./
RUN go mod download
RUN go mod tidy

# Copiar restante do código
COPY . .

# Compilar a aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o dashboard-api cmd/api/main.go

# Stage 2: Runner
FROM alpine:3.21 AS runner

RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copiar binário
COPY --from=builder /app/dashboard-api .

# Copiar .env (será sobrescrito pelo docker-compose)
COPY --from=builder /app/.env.example .env

EXPOSE 8080

CMD ["./dashboard-api"]

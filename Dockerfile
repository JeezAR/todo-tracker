# --- Etapa 1: Builder ---
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Inicializar o copiar go.mod si existe
COPY go.mod ./
RUN go mod download 2>/dev/null || true

COPY . .

# Compilación estática optimizada
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main .

# --- Etapa 2: Runtime ultra ligero ---
FROM scratch

WORKDIR /app

COPY --from=builder /app/main .

EXPOSE 8080

ENTRYPOINT ["./main"]
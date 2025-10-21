# ---------- СТАДИЯ СБОРКИ ----------
    FROM golang:1.25-alpine AS build

    # Создаём рабочую директорию
    WORKDIR /app
    
    # Копируем модули и скачиваем зависимости
    COPY go.mod go.sum ./
    RUN go mod download
    
    # Копируем остальной код
    COPY . .
    
    # Сборка бинарника (для Linux, без CGO)
    RUN CGO_ENABLED=0 GOOS=linux go build -o /subscription-service ./cmd/server
    
    
    # ---------- СТАДИЯ ЗАПУСКА ----------
    FROM alpine:3.20
    
    # Меняем зеркало (чтобы избежать ошибок при установке пакетов)
    RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.edge.kernel.org/g' /etc/apk/repositories
    
    # Устанавливаем сертификаты
    RUN apk add --no-cache ca-certificates
    
    # Копируем бинарник из стадии сборки
    COPY --from=build /subscription-service /subscription-service
    
    # Открываем порт (тот, что в config.yaml — 8080)
    EXPOSE 8080
    
    # Запуск приложения
    CMD ["/subscription-service"]
    
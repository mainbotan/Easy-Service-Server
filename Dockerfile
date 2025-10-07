FROM golang:1.21-alpine

WORKDIR /app

# Устанавливаем air для hot reload
RUN go install github.com/cosmtrek/air@latest

# Копируем go.mod и go.sum
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN go build -o /bin/api ./cmd/api

# Экспортируем порт
EXPOSE 8080

# Запускаем с air для hot reload
CMD ["air", "-c", ".air.toml"]
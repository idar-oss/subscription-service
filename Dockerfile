FROM golang:1.21-alpine AS builder

WORKDIR /app

# Копируем go.mod и go.sum
COPY go.mod go.sum ./

# Включаем модули и скачиваем зависимости
RUN go env -w GOPROXY=https://goproxy.io,direct
RUN go mod download

# Копируем остальной код
COPY . .

# Собираем приложение
RUN go build -o main ./cmd/app

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/docs ./docs
COPY --from=builder /app/.env .

EXPOSE 8080

CMD ["./main"]
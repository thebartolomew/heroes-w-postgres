## Этап 1: Сборка
#FROM golang:1.25-alpine AS builder
#WORKDIR /app
#COPY . .
#RUN go build -o main .
#
## Этап 2: Запуск
#FROM alpine:latest
#RUN apk --no-cache add ca-certificates
#WORKDIR /root/
#
## Копируем бинарник
#COPY --from=builder /app/main .
#
## Используем кавычки в JSON-формате (это самый надежный способ для Docker)
#COPY --from=builder ["/app/anime gallery", "./anime gallery"]
#
#EXPOSE 8080
#CMD ["./main"]
#



# Этап 1: Сборка
FROM golang:1.25-alpine AS builder
WORKDIR /app

# Сначала копируем только файлы зависимостей (для кэширования слоев)
COPY go.mod go.sum ./
RUN go mod download

# Копируем всё остальное и собираем
COPY . .
RUN go build -o main .

# Этап 2: Запуск (Финальный легкий образ)
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Копируем только то, что нужно для работы
COPY --from=builder /app/main .
COPY --from=builder ["/app/anime gallery", "./anime gallery"]

EXPOSE 8080
CMD ["./main"]
# L0

Демонстрационный сервис для отображения данных о заказе.

## Стек
- Go
- PostgreSQL
- NATS Streaming
- In-memory кэш с восстановлением из БД

## Запуск

1. `docker-compose up -d`
2. `go run .`
3. В другом терминале: `go run cmd/publisher/main.go`
4. Открой: http://127.0.0.1:8080/order/b563feb7b2b84b6test
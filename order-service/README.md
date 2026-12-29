# Order Service

Сервис заказов на Gin и GORM. Отдельный Go-модуль внутри репозитория `catalog-service`.

## Запуск

```bash
cd order-service
make up   # PostgreSQL на порту 5430
make run  # HTTP-сервер на порту 8082
curl http://localhost:8082/health
```

Настройки читаются из `.env`, пример — в `.env.example`. Остальные команды: `make help`.

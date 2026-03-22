# IT Equipment Tracker (ITOTDEL)

Простое веб-приложение для учёта IT-оборудования: сотрудники, оборудование и журнал выдач/возвратов.

## Запуск

Требуется `docker` и `docker compose`.

```bash
docker compose up --build
```

После запуска:
- `http://localhost/` (web)
- `http://localhost/api/v1/health` (backend health)

## Переменные окружения

Backend использует `DATABASE_URL` из `docker-compose.yml`.

## TODO

На MVP-уровне сейчас реализован только каркас. Дальше добавим миграции, REST API и UI.

## Smoke (быстрая проверка)

Запустите:

```bash
docker compose up -d --build
```

Проверьте health:

```bash
curl http://localhost/api/v1/health
```

Быстрый сценарий (пример через `curl`):

```bash
# 1) сотрудник
EMPLOYEE_ID=$(curl -s -X POST http://localhost/api/v1/employees \
  -H "Content-Type: application/json" \
  -d "{\"full_name\":\"Test User\",\"email\":null,\"department\":\"IT\"}" | jq -r .id)

# 2) оборудование
EQUIPMENT_ID=$(curl -s -X POST http://localhost/api/v1/equipment \
  -H "Content-Type: application/json" \
  -d "{\"inventory_number\":\"inv-001\",\"name\":\"Laptop\",\"category\":\"laptop\",\"status\":\"in_stock\",\"serial_number\":null,\"notes\":null}" | jq -r .id)

# 3) выдача
curl -X POST "http://localhost/api/v1/equipment/$EQUIPMENT_ID/events" \
  -H "Content-Type: application/json" \
  -d "{\"event_type\":\"assign\",\"employee_id\":\"$EMPLOYEE_ID\",\"performed_by\":\"smoke\",\"comment\":null}"

# 4) возврат
curl -X POST "http://localhost/api/v1/equipment/$EQUIPMENT_ID/events" \
  -H "Content-Type: application/json" \
  -d "{\"event_type\":\"return\",\"employee_id\":null,\"performed_by\":\"smoke\",\"comment\":null}"

# 5) проверить статус
curl http://localhost/api/v1/equipment/$EQUIPMENT_ID | jq .equipment.status
```

Если `docker` не запущен или недоступен, выполните `go test ./...` (интеграционные тесты пропускаются без `DATABASE_URL`).


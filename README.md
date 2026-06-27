# Go Tasks API

REST API для управления списком задач.

Сервис работает в памяти, без базы данных.  
Все ответы и ошибки возвращаются в JSON.

## Запуск

```bash
go mod tidy
go run ./cmd/server
```

Сервер запустится на:

```text
http://localhost:8080
```

## Модель данных

```json
{
  "id": 1,
  "title": "Learn Go",
  "done": false,
  "created_at": "2026-06-27T12:00:00Z"
}
```

## Формат ошибки

```json
{
  "error": "message"
}
```

## Эндпоинты

| Метод | URL | Описание | Успешный код |
|---|---|---|---|
| GET | `/health` | Проверка работоспособности сервиса | 200 |
| GET | `/tasks` | Получить список задач | 200 |
| POST | `/tasks` | Создать задачу | 201 |
| GET | `/tasks/{id}` | Получить задачу по ID | 200 |
| PUT | `/tasks/{id}` | Полностью обновить задачу | 200 |
| DELETE | `/tasks/{id}` | Удалить задачу | 204 |

## Примеры curl

### Health-check

```bash
curl -i http://localhost:8080/health
```

Ответ:

```json
{
  "status": "ok"
}
```

---

### Получить список задач

```bash
curl -i http://localhost:8080/tasks
```

Ответ:

```json
[]
```

---

### Создать задачу

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Go","done":false}'
```

Ответ:

```json
{
  "id": 1,
  "title": "Learn Go",
  "done": false,
  "created_at": "2026-06-27T12:00:00Z"
}
```

---

### Ошибка создания задачи без title

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"done":false}'
```

Ответ:

```json
{
  "error": "title is required"
}
```

---

### Получить задачу по ID

```bash
curl -i http://localhost:8080/tasks/1
```

Ответ:

```json
{
  "id": 1,
  "title": "Learn Go",
  "done": false,
  "created_at": "2026-06-27T12:00:00Z"
}
```

---

### Ошибка получения отсутствующей задачи

```bash
curl -i http://localhost:8080/tasks/999
```

Ответ:

```json
{
  "error": "task not found"
}
```

---

### Обновить задачу

```bash
curl -i -X PUT http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Go deeply","done":true}'
```

Ответ:

```json
{
  "id": 1,
  "title": "Learn Go deeply",
  "done": true,
  "created_at": "2026-06-27T12:00:00Z"
}
```

---

### Ошибка обновления с пустым title

```bash
curl -i -X PUT http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"","done":true}'
```

Ответ:

```json
{
  "error": "title is required"
}
```

---

### Удалить задачу

```bash
curl -i -X DELETE http://localhost:8080/tasks/1
```

Успешный ответ:

```text
HTTP/1.1 204 No Content
```

---

### Ошибка удаления отсутствующей задачи

```bash
curl -i -X DELETE http://localhost:8080/tasks/999
```

Ответ:

```json
{
  "error": "task not found"
}
```

---

### Неподдерживаемый метод

```bash
curl -i -X PATCH http://localhost:8080/tasks/1
```

Ответ:

```json
{
  "error": "method not allowed"
}
```
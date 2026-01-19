# Web Server Go Subscription

REST API сервер на Go для управления подписками пользователей.
Сервис предоставляет функциональность для создания, чтения, обновления и удаления подписок,
а также для подсчета общей стоимости подписок по различным критериям.

## Возможности

- ✅ CRUD операции для подписок
- ✅ Получение подписки по ID
- ✅ Подсчет суммы подписок по пользователю, сервису и периоду
- ✅ Health check endpoint
- ✅ Swagger документация
- ✅ Логирование всех операций
- ✅ Middleware для обработки запросов
- ✅ Docker контейнеризация
- ✅ Миграции базы данных

## Технологический стек

- **Язык**: Go 1.25
- **База данных**: PostgreSQL 16
- **Миграции**: Goose
- **Логирование**: Logrus
- **Документация**: Swagger
- **Контейнеризация**: Docker, Docker Compose

## Требования

- Go 1.25 или выше
- PostgreSQL 16 или выше
- Docker и Docker Compose (для контейнеризации)
- Make (опционально, для удобства работы)

## Установка и запуск

### Запуск с Docker Compose

1. Создайте файл `.env` в корне проекта:
```env
# Порт HTTP сервера
PORT=8080

# Настройки PostgreSQL
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=subscriptions
```

2. Запустите контейнеры:
```bash
docker-compose up -d, либо make-run
```

3. Сервер будет доступен по адресу `http://localhost:8080`

### Переменные окружения

| Переменная | Описание | Значение по умолчанию |
|------------|----------|----------------------|
| `PORT` | Порт HTTP сервера | `8080` |
| `POSTGRES_HOST` | Хост PostgreSQL | `localhost` |
| `POSTGRES_PORT` | Порт PostgreSQL | `5432` |
| `POSTGRES_USER` | Пользователь PostgreSQL | `postgres` |
| `POSTGRES_PASSWORD` | Пароль PostgreSQL | `postgres` |
| `POSTGRES_DB` | Имя базы данных | `subscriptions` |

## API Документация

### Базовый URL

```
http://localhost:8080
```

### Endpoints

#### 1. Добавление подписки

**POST** `/add/`

Создает новую подписку.

**Request Body:**
```json
{
  "service_name": "Netflix",
      "price": 10,
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "start_date": "2024-01-01T00:00:00Z"
}
```

**Response:**
```json
{
  "result": "ok",
  "errors": false
}
```

**Status Codes:**
- `200 OK` - Подписка успешно создана
- `400 Bad Request` - Ошибка валидации данных

---

#### 2. Получение подписки по ID

**GET** `/get/?id={id}`

Получает информацию о подписке по её ID.

**Query Parameters:**
- `id` (required) - ID подписки (int64)

**Response:**
```json
{
  "id": 1,
  "service_name": "Netflix",
  "price": 10,
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "start_date": "2024-01-01T00:00:00Z"
}
```

**Status Codes:**
- `200 OK` - Подписка найдена
- `400 Bad Request` - Неверный формат ID
- `404 Not Found` - Подписка не найдена

---

#### 3. Обновление подписки

**PATCH** `/update/`

Обновляет существующую подписку.

**Request Body:**
```json
{
  "id": 1,
  "service_name": "Netflix Premium",
  "price": 15,
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "start_date": "2024-01-01T00:00:00Z"
}
```

**Response:**
```json
{
  "result": "ok",
  "errors": false
}
```

**Status Codes:**
- `200 OK` - Подписка успешно обновлена
- `400 Bad Request` - Ошибка валидации данных или подписка не найдена

---

#### 4. Удаление подписки

**DELETE** `/delete/?id={id}`

Удаляет подписку по её ID.

**Query Parameters:**
- `id` (required) - ID подписки (int64)

**Status Codes:**
- `204 No Content` - Подписка успешно удалена
- `400 Bad Request` - Неверный формат ID или подписка не найдена

---

#### 5. Подсчет суммы подписок

**GET** `/sum/?user_id={user_id}&service_name={service_name}&start_date={start_date}`

Подсчитывает общую стоимость подписок пользователя с возможностью фильтрации по сервису и дате начала.

**Query Parameters:**
- `user_id` (required) - UUID пользователя
- `service_name` (optional) - Название сервиса (частичное совпадение, case-insensitive)
- `start_date` (optional) - Дата начала в формате `YYYY-MM-DD` (фильтр по подпискам с датой >= указанной)

**Примеры запросов:**

1. Сумма всех подписок пользователя:
```
GET /sum/?user_id=550e8400-e29b-41d4-a716-446655440000
```

2. Сумма подписок пользователя на конкретный сервис:
```
GET /sum/?user_id=550e8400-e29b-41d4-a716-446655440000&service_name=Netflix
```

3. Сумма подписок пользователя с определенной даты:
```
GET /sum/?user_id=550e8400-e29b-41d4-a716-446655440000&start_date=2024-01-01
```

4. Комбинированный фильтр:
```
GET /sum/?user_id=550e8400-e29b-41d4-a716-446655440000&service_name=Netflix&start_date=2024-01-01
```

**Response:**
```json
{
  "total_price": 30
}
```

**Status Codes:**
- `200 OK` - Запрос выполнен успешно
- `400 Bad Request` - Неверный формат параметров
- `500 Internal Server Error` - Ошибка сервера

---

#### 6. Health Check

**GET** `/health/`

Проверяет работоспособность сервера.

**Response:**
```
ok
```

**Status Codes:**
- `200 OK` - Сервер работает

---

#### 7. Список всех подписок пользователя

**GET** `/getList/?user_id={user_id}`

Выводить список подписок пользователя

**Query Parameters:**
- `user_id` (required) - UUID пользователя

**Response:**
```json
[{
  "list": {
    "id": 1,
    "service_name": "Netflix Premium",
    "price": 15,
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "start_date": "2024-01-01T00:00:00Z"
  }
}]
```

**Status Codes:**
- `200 OK` - Сервер работает

---

#### 8. Swagger Документация

**GET** `/swagger/`

Интерактивная Swagger документация API.

Доступна по адресу: `http://localhost:8080/swagger/`


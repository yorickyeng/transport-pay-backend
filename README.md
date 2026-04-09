# Transport Pay Backend

REST API сервер для авторизации платежей транспортными картами (MIFARE).

## Стек технологий

- **Язык:** Go 1.21+
- **База данных:** SQLite3
- **Миграции:** Goose
- **Web-фреймворк:** Gin
- **Аутентификация:** JWT
- **Документация:** Swagger
- **Веб-сервер:** Nginx (TLS/HTTPS)
- **Контейнеризация:** Docker (Multi-stage build)

## Структура проекта

```
transport-pay-backend/
├── cmd/api/                 # Точка входа приложения
│   └── main.go
├── internal/
│   ├── database/            # Подключение к БД и миграции
│   ├── handler/             # HTTP обработчики
│   ├── middleware/          # JWT middleware
│   ├── model/               # Модели данных
│   └── service/             # Бизнес-логика
├── migrations/              # SQL миграции Goose
├── nginx/
│   ├── certs/               # SSL сертификаты
│   ├── Dockerfile           # Docker конфигурация
│   ├── nginx.conf           # Конфигурация Nginx
│   ├── supervisord.conf     # Конфигурация supervisord
│   └── entrypoint.sh        # Скрипт запуска
├── docs/                    # Swagger документация
├── go.mod
└── README.md
```

## База данных

### Таблицы:

1. **users** - пользователи системы
   - id, login, password_hash, is_admin, created_at, updated_at

2. **terminals** - платежные терминалы
   - id, serial_number, installation_address, name, created_at, updated_at

3. **keys** - ключи шифрования
   - id, key_value, description, created_at, updated_at

4. **cards** - транспортные карты MIFARE
   - id, card_number, balance, is_blocked, owner_name, key_id, created_at, updated_at

5. **transactions** - транзакции
   - id, amount, card_id, terminal_id, created_at

## Быстрый старт

### Запуск через Docker (рекомендуется)

```bash
# Сборка Docker образа
docker build -t transport-pay-backend -f nginx/Dockerfile .

# Запуск контейнера
docker run -d -p 8888:8888 --name transport-pay transport-pay-backend

# Доступ к API: https://localhost:8888/api/v1
# Доступ к Swagger: https://localhost:8888/api/v1/swagger
```

### Локальная разработка

```bash
# Установка зависимостей
go mod download

# Запуск миграций
goose -dir migrations sqlite3 ./transport_pay.db up

# Запуск сервера (порт 8080)
go run cmd/api/main.go

# Для доступа через Nginx с TLS, используйте Docker
```

## API Endpoints

### Аутентификация

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | `/api/v1/login` | Вход пользователя, получение JWT токена |

### Терминал (публичные)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | `/api/v1/auth-transaction` | Авторизация транзакции |
| GET | `/api/v1/fetch-keys` | Получение всех ключей |

### Пользователи (требуется JWT)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | `/api/v1/users/:id` | Получить пользователя |
| PUT | `/api/v1/users/:id` | Обновить пользователя |
| POST | `/api/v1/admin/users` | Создать пользователя (admin) |
| GET | `/api/v1/admin/users` | Список пользователей (admin) |
| DELETE | `/api/v1/admin/users/:id` | Удалить пользователя (admin) |

### Терминалы (требуется JWT)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | `/api/v1/terminals` | Список терминалов |
| GET | `/api/v1/terminals/:id` | Получить терминал |
| POST | `/api/v1/admin/terminals` | Создать терминал (admin) |
| PUT | `/api/v1/admin/terminals/:id` | Обновить терминал (admin) |
| DELETE | `/api/v1/admin/terminals/:id` | Удалить терминал (admin) |

### Карты (требуется JWT)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | `/api/v1/cards` | Список карт |
| GET | `/api/v1/cards/:id` | Получить карту |
| POST | `/api/v1/admin/cards` | Создать карту (admin) |
| PUT | `/api/v1/admin/cards/:id` | Обновить карту (admin) |
| DELETE | `/api/v1/admin/cards/:id` | Удалить карту (admin) |

### Ключи (требуется JWT + admin)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | `/api/v1/admin/keys` | Список ключей (admin) |
| GET | `/api/v1/admin/keys/:id` | Получить ключ (admin) |
| POST | `/api/v1/admin/keys` | Создать ключ (admin) |
| PUT | `/api/v1/admin/keys/:id` | Обновить ключ (admin) |
| DELETE | `/api/v1/admin/keys/:id` | Удалить ключ (admin) |

### Транзакции (требуется JWT)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | `/api/v1/transactions` | Список транзакций |
| GET | `/api/v1/transactions/:id` | Получить транзакцию |
| POST | `/api/v1/admin/transactions` | Создать транзакцию (admin) |
| DELETE | `/api/v1/admin/transactions/:id` | Удалить транзакцию (admin) |

### Документация

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | `/api/v1/swagger/*any` | Swagger UI |

## Примеры запросов

### Регистрация первого пользователя (через БД)

```sql
-- Пароль: admin123 (хеш bcrypt)
INSERT INTO users (login, password_hash, is_admin) 
VALUES ('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', true);
```

### Вход

```bash
curl -X POST https://localhost:8888/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"login": "admin", "password": "admin123"}'
```

### Авторизация транзакции

```bash
curl -X POST https://localhost:8888/api/v1/auth-transaction \
  -H "Content-Type: application/json" \
  -d '{"card_number": "CARD001", "amount": 50.00, "terminal_id": 1}'
```

### Получение ключей

```bash
curl -X GET https://localhost:8888/api/v1/fetch-keys
```

## Переменные окружения

| Переменная | Описание | По умолчанию |
|------------|----------|--------------|
| `DB_PATH` | Путь к файлу БД SQLite | `./transport_pay.db` |
| `MIGRATIONS_DIR` | Путь к директории с миграциями | `./migrations` |
| `JWT_SECRET` | Секретный ключ для JWT | `your-secret-key-change-in-production` |

## Безопасность

- Все пароли хешируются с помощью bcrypt
- JWT токены действительны 24 часа
- Административные функции доступны только пользователям с `is_admin = true`
- TLS 1.2+ для всех HTTPS соединений
- Ключи шифрования доступны только администраторам

## Лицензия

Учебный проект для лабораторной работы.

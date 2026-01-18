# 📚 REST API на Go (Gin, GORM, Redis, JWT)

Этот проект реализует **REST API сервис** на языке Go с использованием фреймворка Gin, ORM GORM, Redis для кеширования и JWT для аутентификации.  
Сервис включает следующие модули:
- 👤 **Auth** — регистрация, вход, JWT токены
- ✍️ **Authors** — управление авторами
- 📖 **Books** — управление книгами
- 💬 **Comments** — комментарии к книгам

---

## 🚀 Технологии
- [Gin](https://github.com/gin-gonic/gin) — быстрый HTTP-фреймворк
- [GORM](https://gorm.io/) — ORM для работы с базой данных
- [Redis](https://redis.io/) — кеш и хранение blacklist токенов
- [JWT](https://github.com/golang-jwt/jwt) — токен-базированная аутентификация

---

## 📂 Структура проекта

``` bash 
project/
│── cmd/
│   └── main.go           # Точка входа
│── internal/
│   ├── models/          # Сущности (User, Author, Book, Comment)
│   ├── repositories/    # Работа с БД (GORM)
│   ├── services/        # Бизнес-логика
│   ├── handlers/        # HTTP-обработчики (Gin)
│   └── middleware/      # JWT, логирование
│── pkg/
│   ├── db.go             # Инициализация GORM
│   ├── redis.go          # Инициализация Redis
│   └── jwt.go            # Утилиты для JWT
│── config/
│   └── .env             # Конфигурация
│── go.mod
|── go.sum 
│── README.md
```


---

## ⚙️ Установка и запуск

### 1. Клонирование репозитория
```bash
git clone https://github.com/ibroxim91/rest_api_golang.git
cd rest_api_golang

```

### 2. Инициализация модулей Go
```bash
go mod tidy
```

### 3. Создание .env файла
В папке config создайте файл .env:

``` bash 
DB_DSN=host=localhost user=admin password=admin12345 dbname=books port=5432 sslmode=disable
JWT_SECRET=supersecret
REDIS_ADDR=localhost:6379
```

### 4. Запуск сервера
``` bash
go run ./cmd/main.go
```

## 🔑 API эндпоинты
### Auth
- POST /register — регистрация нового пользователя

- POST /login — вход и получение JWT токена

### Authors

- POST /api/authors — создать автора

- GET /api/authors — список авторов

### Books

- POST /api/books — создать книгу

- GET /api/books — список книг

### Comments

- POST /api/comments — добавить комментарий

- POST /api/comments/list — получить комментарии к книге

### 🛡️ Middleware

- JWT Auth — защита всех /api/* эндпоинтов

- Redis — кеширование и хранение blacklist токенов

### 📌 Архитектура
- Проект построен по принципу слоистой архитектуры:

- Handler — принимает HTTP-запросы

- Service — бизнес-логика

- Repository — работа с базой данных

- Model — сущности и структуры данных
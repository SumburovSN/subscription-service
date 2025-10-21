# 🧾 Subscription Service

**Subscription Service** — это REST API для управления подписками пользователей.  
Сервис позволяет создавать, просматривать, обновлять и удалять подписки, а также получать суммарную стоимость всех активных подписок пользователя.

---

## 🚀 Возможности

- **Создание подписки**  
- **Получение подписки по ID**  
- **Обновление подписки**  
- **Удаление подписки**  
- **Получение списка всех подписок**  
- **Получение общей суммы подписок пользователя**
- **Swagger UI** для интерактивной документации

---

## 🧱 Стек технологий

- **Go 1.25**
- **PostgreSQL 15**
- **Docker & Docker Compose**
- **Chi Router**
- **SQLX**
- **Logrus**
- **Swagger (swaggo/swag)**

---

## 🐳 Запуск с Docker

### 1. Клонируйте репозиторий

```bash
git clone https://github.com/SumburovSN/subscription-service.git
cd subscription-service

docker compose up --build

3. Swagger UI

Документация доступна по адресу:
📘 http://localhost:8080/swagger/index.html

📦 Docker Hub

Готовый образ доступен здесь:
👉 sumburovsn/subscription-service

Вы можете запустить его напрямую, но нужно будет указать URL базы данных, например так:
docker run -p 8080:8080 -e DATABASE_URL="postgres://postgres:postgres@host.docker.internal:5432/subscriptions_db?sslmode=disable" sumburovsn/subscription-service


📊 Пример запроса
Создание подписки:
curl -X POST http://localhost:8080/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'

subscription-service/
├── cmd/
│   └── server/         # Точка входа в приложение
├── handlers/           # HTTP-хендлеры
├── internal/
│   ├── config/         # Конфигурация
│   ├── db/             # Подключение к БД
│   └── docs/           # Swagger-документация
├── migrations/         # SQL-миграции
├── Dockerfile
├── docker-compose.yml
├── go.mod / go.sum
└── README.md

Для удобства два bash-script:
docker-push.sh - Скрипт для сборки и пуша Docker-образа с авто-инкрементом версии
seed-subscriptions - Скрипт для заполнения БД 10 первоначальными примерными записями


🪪 Лицензия
MIT License © 2025 Сергей Сумбуров



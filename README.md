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

🚀 Запуск проекта
🐳 Вариант 1: запуск всего стека (App + PostgreSQL)

Этот вариант поднимет полностью рабочее окружение — базу данных, миграции и сервис.

Склонируй репозиторий:

git clone https://github.com/SumburovSN/subscription-service.git
cd subscription-service


Проверь переменные в.env файле:


Запусти приложение:

docker compose up --build


После запуска сервис будет доступен по адресу:
👉 http://localhost:8080

🧩 Вариант 2: запуск только приложения из Docker Hub

Если у тебя уже есть запущенная база данных PostgreSQL, можно использовать только готовый образ:

docker run -p 8080:8080 \
  -e DATABASE_URL="postgres://postgres:postgres@host.docker.internal:5432/subscriptions_db?sslmode=disable" \
  sumburovsn/subscription-service


💡 Замени host.docker.internal на IP своей машины, если ты на Linux (172.17.0.1 по умолчанию).
💡 Переменная DATABASE_URL обязательна — без неё приложение не сможет подключиться к базе данных.

🔗 Образ Docker Hub

📦 Docker Hub: sumburovsn/subscription-service (https://hub.docker.com/repository/docker/sumburovsn/subscription-service/general)

3. Swagger UI

Документация доступна по адресу:
📘 http://localhost:8080/swagger/index.html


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
seed_subscriptions.sh - Скрипт для заполнения БД 10 первоначальными примерными записями


🪪 Лицензия
MIT License © 2025 Сергей Сумбуров



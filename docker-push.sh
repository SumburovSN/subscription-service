#!/bin/bash

# ==============================
# Скрипт для сборки и пуша Docker-образа с авто-инкрементом версии
# ==============================

USERNAME="sumburovsn"            # твой Docker Hub username
REPO="subscription-service"      # имя репозитория на Docker Hub
VERSION_FILE=".docker_version"   # файл для хранения текущей версии

# Получаем текущую версию
if [ -f $VERSION_FILE ]; then
    VERSION=$(cat $VERSION_FILE)
else
    VERSION=0
fi

# Увеличиваем версию на 1
VERSION=$((VERSION + 1))

# Сохраняем новую версию
echo $VERSION > $VERSION_FILE

# Полный тег
IMAGE="$USERNAME/$REPO:v$VERSION"

echo "=== Сборка Docker-образа $IMAGE ==="
docker build -t $IMAGE .

if [ $? -ne 0 ]; then
    echo "Ошибка сборки образа!"
    exit 1
fi

echo "=== Вход в Docker Hub ==="
docker login

if [ $? -ne 0 ]; then
    echo "Ошибка логина в Docker Hub!"
    exit 1
fi

echo "=== Пуш Docker-образа на Docker Hub ==="
docker push $IMAGE

if [ $? -ne 0 ]; then
    echo "Ошибка пуша образа!"
    exit 1
fi

echo "=== Готово! Образ $IMAGE успешно отправлен на Docker Hub ==="

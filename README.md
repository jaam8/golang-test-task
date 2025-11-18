# golang-test-task

## Установка и запуск

1. Клонируйте репозиторий:
```bash
git clone https://github.com/jaam8/golang-test-task.git
cd golang-test-task
```

2. Скопируйте файл `.env.example` в `.env`, по желанию измените переменные окружения:
```bash
cp .env.example .env
```

3. Для сборки и запуска выполните:
```bash
docker compose up -d
```

4. Для поднятия миграций возпользуйтесь командой:
```bash
make migration-up
```

#### По умолчанию сервис будет доступен по адресу: [`http://localhost:8080`](http://localhost:8080)
#### swagger будет доступен по адресу: [`http://localhost:8080/swagger/index.html`](http://localhost:8080/swagger/index.html)

## Тестирование
Для запуска тестов используйте команду:

```bash
make test
```
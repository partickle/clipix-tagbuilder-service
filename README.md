# clipix-tagbuilder-service

Go микросервис, который присваивает теги изображениям через Google Cloud Vision API (Label Detection).

## Структура

- `cmd/tagbuilder` - точка входа сервиса.
- `internal/config` - загрузка конфигурации из переменных окружения.
- `internal/http` - HTTP сервер и обработчики.
- `internal/vision` - клиент для Google Cloud Vision API.

## Требования

- Go 1.24+
- Проект в Google Cloud с включенным Vision API
- Service Account JSON и переменная `GOOGLE_APPLICATION_CREDENTIALS`

## Запуск

1. Скопируй `.env.example` в `.env` и задай значения.
2. Установи зависимости:

```bash
go mod tidy
```

3. Запусти сервис:

```bash
go run ./cmd/tagbuilder
```

Сервис поднимется на `http://localhost:8080` (или `PORT`).

## API

### Healthcheck

`GET /healthz`

Ответ:

```json
{"status":"ok"}
```

### Получить теги

`POST /v1/tags`

Тело запроса:

```json
{
  "image_uri": "gs://my-bucket/my-image.jpg",
  "limit": 10
}
```

`image_uri` обязателен, `limit` опционален.

Ответ:

```json
{
  "tags": ["Cat", "Whiskers", "Mammal"]
}
```

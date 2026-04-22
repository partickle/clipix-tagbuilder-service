# clipix-tagbuilder-service

Go-микросервис для анализа изображений и получения тегов (labels) через Google Cloud Vision API.

## Project tree

```text
.
├── cmd
│   └── tagbuilder
│       └── main.go
├── internal
│   ├── client
│   │   └── vision
│   │       └── client.go
│   ├── config
│   │   ├── config.go
│   │   └── errors.go
│   ├── handler
│   │   └── http
│   │       ├── handler.go
│   │       ├── middleware.go
│   │       └── server.go
│   └── service
│       └── analyzer
│           ├── service.go
│           └── service_test.go
├── .env.example
├── Dockerfile
├── go.mod
└── README.md
```

## Требования

- Go 1.25+
- Включенный Google Cloud Vision API
- Service Account JSON
- Переменная `GOOGLE_APPLICATION_CREDENTIALS`

## Environment variables

- `PORT` - порт HTTP сервера (default: `8080`)
- `MAX_UPLOAD_MB` - максимальный размер загружаемого файла в MB (default: `10`)
- `GOOGLE_APPLICATION_CREDENTIALS` - путь к service-account JSON

## Локальный запуск

```bash
go mod tidy
go run ./cmd/tagbuilder
```

Healthcheck:

```bash
curl http://localhost:8080/healthz
```

## Docker запуск

Сборка:

```bash
docker build -t clipix-tagbuilder-service .
```

Запуск:

```bash
docker run --rm -p 8080:8080 \
  -e PORT=8080 \
  -e MAX_UPLOAD_MB=10 \
  -e GOOGLE_APPLICATION_CREDENTIALS=/secrets/gcp.json \
  -v $(pwd)/secrets:/secrets \
  clipix-tagbuilder-service
```

## API

### POST /analyze

Возвращает массив тегов от Google Vision Label Detection.

Вариант 1: JSON с URL изображения:

```bash
curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d '{"image_url":"https://example.com/cat.jpg","limit":8}'
```

Вариант 2: multipart/form-data с файлом:

```bash
curl -X POST http://localhost:8080/analyze \
  -F "image=@./cat.jpg" \
  -F "limit=10"
```

Вариант 3: multipart/form-data с URL:

```bash
curl -X POST http://localhost:8080/analyze \
  -F "image_url=https://example.com/cat.jpg" \
  -F "limit=10"
```

Пример ответа:

```json
{
  "tags": ["Cat", "Whiskers", "Mammal"]
}
```

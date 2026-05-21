# Go URL Shortener

## Endpoints

- `POST /shorten`
- `GET /{code}`
- `GET /links/{code}`

## Local run

```bash
make up
```

```bash
cp .env.example .env
go run ./cmd/api
```

## Test

```bash
make test
```

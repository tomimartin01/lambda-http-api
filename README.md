# lambda-http-api

HTTP API for insurance quote calculation and validation. The same business logic is exposed through two entry points: a local HTTP server and an AWS Lambda function.

## Structure

```
cmd/
  http/        → local HTTP server (net/http, port 8080)
  lambda/      → AWS Lambda handler (API Gateway HTTP API v2)
internal/
  api/quote/   → handlers, DTOs, helpers
  core/        → domain logic (Calculate, Validate)
```

## Entry points

### `cmd/http` — Local HTTP server

Runs a standard Go HTTP server on port `8080`. Useful for local development without any AWS dependency.

```bash
go run ./cmd/http
```

### `cmd/lambda` — AWS Lambda

Handles requests from API Gateway HTTP API (v2). Deployed as a container image on `provided.al2023` runtime (ARM64).

```bash
docker build -t lambda-quote .
```

## Endpoints

### `GET /`

Health check.

**Response**
```json
{"message": "OK!"}
```

---

### `POST /quote`

Calculates an insurance quote.

**Request**
```json
{
  "age": 30,
  "productType": "auto",
  "insuredAmount": 10000
}
```

**Response**
```json
{
  "basePremium": 500,
  "ageSurcharge": 0,
  "productSurcharge": 0,
  "finalPremium": 500
}
```

---

### `POST /quote/validate`

Validates the input for a quote request.

**Request**
```json
{
  "age": 30,
  "productType": "auto",
  "insuredAmount": 10000
}
```

**Response**
```json
{
  "valid": true
}
```

**Product types:** `auto`, `home`

```markdown
# HNGI14 Stage 1 Backend - Data Persistence & API Design

A Go-based REST API that aggregates gender, age, and nationality predictions from multiple external APIs, applies business logic, and persists the results in a PostgreSQL database with idempotency support.

## 🚀 Live API Base URL

`https://your-deployed-app-url.com`

> Replace with your actual Render/Vercel/other deployed URL.

## 📋 Features

- **POST** `/api/profiles` – Accepts a name, fetches data from:
  - [Genderize.io](https://genderize.io)
  - [Agify.io](https://agify.io)
  - [Nationalize.io](https://nationalize.io)
- Aggregates responses and applies classification:
  - `age_group`: child (0–12), teenager (13–19), adult (20–59), senior (60+)
  - `country_id`: country with highest probability from Nationalize
- Stores processed profile in PostgreSQL with **UUID v7** primary key and UTC timestamp
- **Idempotent** – Returns existing record if name already exists
- Input validation with appropriate HTTP status codes (400, 422)
- Graceful error handling for missing/null fields from external APIs
- CORS enabled (`Access-Control-Allow-Origin: *`)

##  Tech Stack

- **Language:** Go 1.21+
- **Database:** PostgreSQL Remote
- **UUID:** UUID v7 (RFC 9562 compliant)
- **External APIs:** Genderize, Agify, Nationalize
- **Deployment:** Render / Vercel / Any cloud platform

## API Documentation

### Endpoint

```
POST /api/profiles
Content-Type: application/json
```

### Request Body

```json
{
  "name": "ella"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | Yes | Non‑empty, non‑numeric string |

### Success Response (201 Created)

```json
{
  "status": "success",
  "data": {
    "id": "0195a8c0-7d4a-7c91-9c2a-1f0a8e5b6d12",
    "name": "ella",
    "gender": "female",
    "gender_probability": 0.99,
    "sample_size": 1234,
    "age": 46,
    "age_group": "adult",
    "country_id": "DRC",
    "country_probability": 0.85,
    "created_at": "2026-04-14T12:00:00Z"
  }
}
```

### Idempotent Response (200 OK)

```json
{
  "status": "success",
  "message": "Profile already exists",
  "data": { ... }
}
```

### Error Responses

| Status Code | Scenario | Example Response |
|-------------|----------|------------------|
| 400 | Missing or empty `name` | `{"status":"error","message":"name is required"}` |
| 422 | `name` is numeric | `{"status":"error","message":"name must be a non‑numeric string"}` |
| 502 | Upstream API failure | `{"status":"error","message":"failed to reach external API"}` |
| 500 | Database/internal error | `{"status":"error","message":"internal server error"}` |

## 🧠 Processing Rules

### Age Group Classification

| Age Range | Group |
|-----------|-------|
| 0–12 | child |
| 13–19 | teenager |
| 20–59 | adult |
| 60+ | senior |

### Edge Cases (No Storage)

- Genderize returns `gender: null` or `count: 0`
- Agify returns `age: null`
- Nationalize returns empty country list

All return `{"status":"error","message":"No prediction available for the provided name"}`


## 🚦 Local Development

### Prerequisites

- Go 1.21+
- PostgreSQL 14+
- [UUID v7 support](https://github.com/gofrs/uuid) 

### Setup

1. **Clone the repository**
   ```bash
   git clone https://github.com/yourusername/hng-stage1-backend.git
   cd hng-stage1-backend
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Configure environment variables**
   Create a `.env` file:
   ```
   PORT=8080
   DATABASE_URL=postgres://username:password@localhost:5432/hng_profiles
   ```

4. **Run database migrations**
   ```bash
   # Example using a simple SQL file
   psql -U postgres -d hng_profiles -f migrations/001_create_profiles.sql
   ```

5. **Start the server**
   ```bash
   go run .
   ```

### Testing with curl

```bash
# Create a profile
curl -X POST http://localhost:8080/api/profiles \
  -H "Content-Type: application/json" \
  -d '{"name":"ella"}'

# Idempotent request (should return existing)
curl -X POST http://localhost:8080/api/profiles \
  -H "Content-Type: application/json" \
  -d '{"name":"ella"}'
```


## Author

- **HNG Username:** Krazy Genus
- **GitHub:** [@LunarKhord](https://github.com/LunarKhord)

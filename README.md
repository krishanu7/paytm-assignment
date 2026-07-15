# URL Shortener

A production-ready URL Shortener built with Go 1.25, `chi` router, and PostgreSQL (`pgx`).

## Features
- **Base62 Encoding:** Short URL codes are generated using Base62 (0-9, A-Z, a-z) representation of sequence IDs.
- **Custom Aliases:** Users can request custom short codes, which are validated for uniqueness.
- **Redis Caching:** Accelerates reads and duplicate URL lookups using a lightning-fast Redis cache layer.
- **Duplicate Detection:** If the same URL is submitted multiple times (without a custom alias), the system returns the existing short URL instead of creating a new entry.
- **Race Condition Prevention:** Uses a Partial Unique Index (`is_custom_alias = FALSE`) to guarantee that concurrent requests shortening the exact same URL cannot generate duplicate auto-generated codes, while still allowing unlimited custom aliases for that URL.
- **Atomic ID Generation:** Utilizes PostgreSQL named sequences to fetch IDs *before* inserting, avoiding the "insert-then-update" anti-pattern.
- **Validation:** Automatically validates incoming URLs for correct format and scheme (`http`/`https`).

---

## 🚀 Quick Start

### 1. Prerequisites
- Docker & Docker Compose (for the PostgreSQL database)
- Go 1.25+

### 2. Start the Database
The project includes a `docker-compose.yml` that sets up a PostgreSQL 16 container and automatically runs the schema migration (`migrations/001_init.sql`).

```bash
# Start the database in the background
docker compose up -d
```

> **Troubleshooting `role "urlshortener" does not exist` error:**
> If you previously saw this error, it was because a local instance of PostgreSQL installed on your Mac running on port 5432 intercepted the connection. 
> **Fix:** We've changed the Docker configuration to expose port **5433** instead. Run `docker compose down && docker compose up -d` to apply this fix!

### 3. Run the Server
```bash
go run ./cmd/server
```
The server will start on port `8080` by default.

---

## 🛠 Configuration (Environment Variables)

| Variable | Default | Description |
|---|---|---|
| `DATABASE_URL` | `postgres://urlshortener:urlshortener@localhost:5433/urlshortener?sslmode=disable` | Connection string for PostgreSQL |
| `REDIS_URL` | `localhost:6379` | Address of the Redis cache server |
| `PORT` | `8080` | Port for the HTTP server to listen on |
| `BASE_URL` | `http://localhost:8080` | The prefix for generated short URLs in the JSON response |

---

## 📖 API Usage

### Shorten a URL (Auto-generated code)
```bash
curl -X POST http://localhost:8080/shorten \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com"}'
```
**Response:** `{"shortUrl":"http://localhost:8080/1"}`

### Shorten a URL (Custom Alias)
```bash
curl -X POST http://localhost:8080/shorten \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com", "alias":"my-custom-name"}'
```
**Response:** `{"shortUrl":"http://localhost:8080/my-custom-name"}`

### Visit a Short URL
Simply open `http://localhost:8080/1` in your browser, or use curl:
```bash
curl -i http://localhost:8080/1
```
*(Returns a `301 Moved Permanently` to the original URL)*

---

## 🧪 Testing

The project includes unit tests for the Base62 logic and integration tests for the HTTP handlers using an in-memory mock repository.

```bash
go test ./...
```

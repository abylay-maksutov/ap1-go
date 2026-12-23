B1
Request line: > GET /books/2 HTTP/1.1
2 request headers: > Host: localhost:8080, > User-Agent: curl/8.23.0
Status line: HTTP/1.1 200 OK
2 response headers: < Content-Type: application/json, < Date: Wed, 23 Dec 2026 03:52:31 GMT>

B2
GET /health → 200 OK
POST /health → 405 Method Not Allowed
GET /books/0 → 400 Bad Request (id < 1)
GET /books/2 → 200 OK
GET /nothing → 404 Not Found

### B3. New endpoint (`GET /books/count`)
Register `GET /books/count` before `GET /books/{id}` so the literal `count` segment stays explicit in `newMux` (even though Go 1.22+ `ServeMux` already prefers fixed segments over `{id}`).

### A2. Concurrency check (50 parallel requests)
Sending 50 concurrent `GET /books/summary` requests under `go run -race .` reports no data race because `s.batch` is only read and `batch.CountChannels` does not mutate shared state. A data race would happen if multiple goroutines concurrently wrote to `catalog.Catalog`'s underlying map (for example, concurrent `POST /books`, `PUT /books/{id}`, or `DELETE /books/{id}` calls) without synchronization.
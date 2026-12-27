# Ricardo Jesus - Junior Go Coding Challenge

A small Go web service that records page visits and returns the number of distinct visitors for a page URL. Everything is kept in memory.

## Requirements

- Go 1.26+

## Running

From the repository root:

```
go run ./cmd/page-visitors
```

The server listens on http://localhost:8080.

## API

| Method | Path | Description |
|---|---|---|
| POST | `/v1/events` | Records a page visit |
| GET | `/v1/visitors?url=...` | Returns the number of distinct visitors for a page |
| GET | `/health` | Checks that the server is running |
| GET | `/docs` | Shows the API documentation in Swagger UI |

Record a visit (returns `204 No Content`):

```
curl -i -X POST http://localhost:8080/v1/events \
  -H "Content-Type: application/json" \
  -d '{"visitor_id":"ana","url":"https://www.deus.ai/work/"}'
```

Count the distinct visitors of a page:

```
curl "http://localhost:8080/v1/visitors?url=https://www.deus.ai/work/"
```

```json
{"url":"https://www.deus.ai/work/","unique_visitors":1}
```

If the page URL contains characters such as `&` or `#`, it must be URL-encoded. With curl, use `-G --data-urlencode "url=<page URL>"`.

You can also try the API in the browser at http://localhost:8080/docs. The spec is in [docs/openapi.yaml](docs/openapi.yaml).

## Tests

The challenge didn't ask for tests, but I included the ones I used to check the service. They cover counting distinct visitors, concurrent access to the store, and invalid requests.

```
go test -race ./...
```

The `-race` flag turns on Go's race detector, which checks for unsafe concurrent access.

## Design decisions

- **Set of visitor IDs per URL:** repeat visits don't change the set, so the count is just its size.
- **`sync.RWMutex`:** counts can be read at the same time, while each write gets exclusive access.
- **Separate store package:** the map and mutex are private, so handlers can only use `Record` and `Count`.
- **chi router:** I started with the standard library router and switched to chi when I added the version prefix. The standard one would also work, but I prefer how chi groups versioned routes in one place.
- **Versioned API (`/v1`):** the API can change later without breaking the website that sends the events.
- **Server timeouts:** Go has no timeouts by default, so I set them to stop slow or idle clients from holding connections open forever.
- **One event per request:** the challenge says each event comes in its own request, so only the first JSON object in the body is read.

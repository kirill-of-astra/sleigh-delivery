# sleigh-delivery

Estimates delivery cost and arrival date, and says whether a gift arrives before Christmas (25 December). Called by `order-service`.

## Requirements

| | |
|---|---|
| Language | Go 1.22 or newer, to build only |
| Dependencies | None. Standard library only, so there is no `go.sum` and nothing to download |
| Port | `8083`, HTTP |
| Storage | None. Stateless |
| Calls other services | No |

## Configuration

| Variable | Required | Default | Meaning |
|---|---|---|---|
| `PORT` | no | `8083` | Port to listen on (all interfaces) |

## Build

Run from the repository root:

```sh
CGO_ENABLED=0 go build -o sleigh-delivery .
```

Result: one static binary, `sleigh-delivery`, the only file needed at runtime. It needs no Go installation, C library, CA certificates or time zone data, so a minimal base image is enough.

## Run

```sh
./sleigh-delivery
```

## Operations

- **Health:** `GET /health` returns `200 {"status":"ok"}`
- **Logs:** stderr
- **Stop:** `SIGTERM`; finishes open requests, up to 5 seconds. The process must receive the signal directly
- **Privileges:** does not need root and writes no files
- **Clock:** uses the current date in UTC when `shipDate` is not given

## API

`GET /estimate?country=FI&shipDate=2026-12-20` returns the estimate, or `400` if the input is invalid.

- `country`: `FI`, `DE`, `GB` or `US`
- `shipDate`: optional, `YYYY-MM-DD`, default today

```sh
curl 'http://localhost:8083/estimate?country=FI&shipDate=2026-12-20'
# {"country":"FI","costCents":500,"arrivalDate":"2026-12-21","arrivesBeforeChristmas":true}
```

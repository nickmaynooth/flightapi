# flightapi

A small flights API built as **two services that communicate over gRPC**

## Architecture

```
HTTP client
   │  REST / JSON
   ▼
┌──────────────────┐      gRPC / Protobuf      ┌────────────────────┐
│ gateway          │ ───────────────────────▶ │ flightservice      │
│ (controller)     │                           │ (backend)          │
│ HTTP server +    │ ◀─────────────────────── │ gRPC server +      │
│ gRPC client      │                           │ repository + DB    │
└──────────────────┘                           └────────────────────┘
                                                         │
                                                         ▼
                                                      Postgres
```

- **gateway** (`cmd/gateway`, `internal/gateway`) — HTTP/REST in, translates each
  request into a gRPC call to the backend, returns JSON.
- **flightservice** (`cmd/flightservice`, `internal/flight`) — the gRPC server;
  owns the Postgres repository and all SQL.
- **`proto/flight.proto`** — the Protobuf contract shared by both sides;
  generated Go lives in `internal/pb` (never hand-edited).

Inside `flightservice`, the data access sits behind a `Repository` **interface**,
so the gRPC server has no idea it is talking to Postgres — it can be faked in
tests and the store can change without touching server logic.

## Endpoints

| Method | Path                        | Description                                   |
|--------|-----------------------------|-----------------------------------------------|
| GET    | `/health`                   | liveness check                                |
| GET    | `/airports/{code}`          | one airport                                   |
| GET    | `/airports/{code}/summary`  | airport + departures + arrivals (concurrent)  |
| GET    | `/flights?from=DUB&to=JFK`  | search flights                                |
| GET    | `/flights/{id}`             | one flight                                    |

## Data

A small curated seed of 20 major airports and ~40 routes lives in
`internal/flight/schema.sql`, which the flight service applies on startup. The
airports and airline names are real; the departure/arrival times and prices are
illustrative sample data.

## Concurrency

`GET /airports/{code}/summary` needs three independent things from the backend —
the airport, its departing flights, and its arriving flights. The gateway fires
all three as **concurrent gRPC calls** with `errgroup` and combines the results.
If any call fails, `errgroup` returns the first error and cancels the shared
context so the others stop early. This is the classic API-gateway pattern: fan
out to the backend, aggregate, respond.

## Run locally

You need **Go** and **Docker** running. Then, from the repo root:

**1. Start Postgres** (via docker compose):
```bash
docker compose up -d
```

**2. Start the backend gRPC service** (terminal 1) — it applies the schema/seed on
first boot:
```bash
DATABASE_URL="postgres://flight:flight@localhost:5432/flightapi" go run ./cmd/flightservice
# → flightservice (gRPC) listening on :50051
```

**3. Start the gateway HTTP service** (terminal 2):
```bash
go run ./cmd/gateway
# → gateway (HTTP) listening on :8080
```

The gateway is now serving REST on **http://localhost:8080**.

To stop: `Ctrl-C` both services, then `docker compose down` (add `-v` to also wipe
the database so it re-seeds fresh next time).

## Call the API

Base URL (local): **http://localhost:8080**

### From the terminal (curl)
```bash
curl -s localhost:8080/health
curl -s localhost:8080/airports/DUB
curl -s localhost:8080/airports/DUB/summary
curl -s "localhost:8080/flights?from=DUB&to=JFK"
curl -s localhost:8080/flights/1
# pretty-print: append  | python3 -m json.tool   (or | jq)
```

### From Bruno (or Postman/Insomnia)
1. Create a new collection, e.g. **flightapi**.
2. Add a collection variable `baseUrl` = `http://localhost:8080` (local) — or the
   Cloud Run URL below to hit the deployed version.
3. Add these **GET** requests (all use `{{baseUrl}}`):

   | Name | Method | URL |
   |------|--------|-----|
   | Health | GET | `{{baseUrl}}/health` |
   | Get airport | GET | `{{baseUrl}}/airports/DUB` |
   | Airport summary | GET | `{{baseUrl}}/airports/DUB/summary` |
   | Search flights | GET | `{{baseUrl}}/flights?from=DUB&to=JFK` |
   | Get flight | GET | `{{baseUrl}}/flights/1` |

   No auth or headers needed — they're plain GET requests returning JSON.

## Live on Google Cloud

The app is deployed on Cloud Run. **Public gateway URL:**

```
https://gateway-fpgg3qdh2a-ew.a.run.app
```

```bash
curl -s https://gateway-fpgg3qdh2a-ew.a.run.app/health
curl -s https://gateway-fpgg3qdh2a-ew.a.run.app/airports/DUB/summary
```

The backend (`flightservice`) is **private** — a direct call returns HTTP 403; only
the gateway can reach it (see [DEPLOY.md](DEPLOY.md) for the auth model).

Google Cloud Console (project `flightapi-476514`):
- Cloud Run services: https://console.cloud.google.com/run?project=flightapi-476514
- Cloud SQL database: https://console.cloud.google.com/sql/instances?project=flightapi-476514

## Tests

```bash
go test ./...          # runs all tests against in-memory fakes (no DB needed)
go test -race ./...    # also verifies the concurrent summary is data-race free
```

Three small tests: `TestHealth` (simplest — hit `/health`, expect 200), the
concurrent `TestAirportSummary` (gateway), and `TestGetAirport`/`TestListFlights`
(backend server, via a fake repository).

## Regenerate protobuf code

Only needed if `proto/flight.proto` changes:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
protoc --go_out=. --go_opt=module=flightapi \
       --go-grpc_out=. --go-grpc_opt=module=flightapi \
       proto/flight.proto
```

## Design decisions

> Draft — review and put into your own words before submitting.

**Two services over gRPC, not one process.** The gateway (HTTP/REST) and the
flight service (data + logic) are deployed and scaled independently, and they
talk over gRPC. gRPC gives a typed, versioned contract (`flight.proto`) and
efficient binary Protobuf messages instead of hand-written JSON on the wire.
The proto file is the single source of truth both sides generate from, so the
client and server can never silently drift out of sync.

**Layering + the `Repository` interface.** Within the backend, HTTP is absent —
the gRPC server depends on a `Repository` interface, and `PostgresRepository`
implements it. Two payoffs: the server is tested against an in-memory fake with
no database (see `server_test.go`), and the storage layer could change without
touching business logic. All SQL is confined to one file.

**errgroup for the summary.** The three reads in the summary are independent, so
running them sequentially would just add up their latencies for no reason. I run
them concurrently with `errgroup`, which over a plain `sync.WaitGroup` gives two
things for free: the first error is propagated, and the shared context is
cancelled so the other in-flight calls stop early. Each goroutine writes only its
own variable, so there is no shared-memory race — verified with `go test -race`.

**Config from the environment.** Both services read `DATABASE_URL`, `PORT`, and
`FLIGHT_SERVICE_ADDR` from environment variables (12-factor). That is what lets
the identical binary run locally and on Cloud Run with no code change.

**Parameterised SQL.** Every query uses positional placeholders (`$1`, `$2`, …)
rather than string concatenation, so user input can never be interpreted as SQL
— the standard defence against SQL injection. The dynamic `ListFlights` query
builds its `WHERE` clause by appending both a placeholder and its argument
together, keeping them aligned.

**Errors mapped per layer.** The repository returns a domain `ErrNotFound`; the
gRPC server maps that to a `codes.NotFound` status; the gateway maps gRPC status
codes to HTTP status codes (404, 400, 500). Each layer speaks its own dialect.

## Deploy (Google Cloud Run + Cloud SQL)

See the deploy runbook. Both services are stateless containers that read their
config from the environment, so each drops onto Cloud Run; the flight service
connects to Cloud SQL Postgres.

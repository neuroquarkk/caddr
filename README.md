# caddr

caddr is a content-addressed blob store that upload bytes over gRPC. Identitical content is stored once and anything no longer referenced is cleaned up automatically. Blobs live in s3-compatible store and postgres handles metadata

## Tech stack

- Go
- gRPC and Protocol Buffer
- PostgreSQL
- SeaweedFS with `aws-sdk-go-v2`
- Caddy
- Prometheus and Grafana
- Docker and Docker Compose

## Quick start

```bash
./scripts/gen-token.sh   # creates secrets/auth_token
docker compose up -d --build
./scripts/gen-caddy-ca.sh

go build -o caddr-cli ./cli
export AUTH_TOKEN_FILE=secrets/auth_token

./caddr-cli ping
```

To add Prometheus and Grafana

```bash
docker compose --profile monitoring up -d
```

End to end check (upload, download, compare and delete a random file)

```bash
./scripts/verify.sh 50  # size in MB
```

## TLS

caddr servers plain gRPC and expects a TLS-terminating proxy in front of it. The included `configs/caddy/Caddyfile` uses Caddy's local CA for `localhost` and `caddy`. Clients must trust Caddy's root certificate which `scripts/get-caddy-ca.sh` extracts

## Bucket and Lifecycle rules

The compose `init-service` creates the bucket and applies `configs/s3/lifecycle.json` (abort incomplete multipart after 1 day and expire `tmp/` objects after 7 days) by running `configs/s3/init.sh`. On another s3-compatible backend, the same script works with AWS CLI

```bash
ENDPOINT_URL=https://s3.example.com BUCKET_NAME=caddr ./configs/s3/init.sh
```

caddr was developed and tested against SeaweedFS

## Configuration

| Variable          | Default                                                | Description                                                  |
| ----------------- | ------------------------------------------------------ | ------------------------------------------------------------ |
| `POSTGRES_URL`    | `postgres://postgres:postgres@localhost:5432/caddr_db` | Postgres connection URL                                      |
| `BLOB_URL`        | `http://localhost:8333`                                | S3 endpoint                                                  |
| `BLOB_KEY`        | `admin`                                                | S3 access key                                                |
| `BLOB_SECRET`     | `secret123`                                            | S3 secret key                                                |
| `BLOB_BUCKET`     | `caddr`                                                | Bucket name (must already exist)                             |
| `AUTH_TOKEN_FILE` | unset                                                  | Path to a file holding the shared token. Unset disables auth |
| `GC_INTERVAL`     | `5m`                                                   | How often garbage collection runs                            |
| `GC_GRACE`        | `30m`                                                  | How long a blob must be unreferenced before it is removed    |
| `MAX_UPLOADS`     | `32`                                                   | Concurrent uploads per instance                              |
| `MAX_DOWNLOADS`   | `96`                                                   | Concurrent downloads per instance                            |
| `LIMIT_WAIT`      | `8s`                                                   | How long a request waits for a free slot before failing      |

The server listens on `:8081` (gRPC) and `:26262` (internal HTTP)

## CLI

The CLI is a gRPC client meant to run on the same host as the server

```
caddr [flags] <command> [args]

  put <file|->               upload a file or stdin, prints the key
  get <key> [file]           download to stdout or a file
  info <key>                 size, hash and content type
  exists <key>
  rm <key>
  claim <hash> [type]        new key for content that is already stored
  ref set <name> <key>       create or update a ref
  ref get <name>
  ref ls
  ref rm <name>
  ping                       check that the server is reachable

flags (before the command):
  -addr string     server address (default "localhost:8081")
  -token string    path to a token file (or set AUTH_TOKEN_FILE)
  -secure          use TLS, trusting secrets/certs/root.crt (default true)
```

To talk to the server without the proxy, pass `-secure=false`

Ref names are lowercase path style names such as `service/name` (letters, digits, `.`, `-`, `_`, up to 255 chars)

## gRPC API

- **ObjectService:** Ping, Upload (client stream), Download (server stream), Delete, Exists, GetMetadata, Claim
- **RefService:** Ping, CreateRef, UpdateRef, GetRef, DeleteRef, ListRefs

Uploads are limited to 1 GiB. The first upload message carries the content-type, if empty, the type is interpretted from the first chunk. This content-type get send back during Downloads in `x-content-type` response header

## Security

- Authentication is a single shared token. Every client holds it can read, delete and claim any object
- Always put TLS in front of the server because the token is sent with every request
- Rotate token by replacing `secrets/auth_token` and restarting the server and its cleint

## Observability

The internal HTTP server on `:26262` exposes

- `GET /metrics` (Prometheus)
- `GET /health/live`
- `GET /health/ready` (checks Postgres and the blob store)

Metrics:

| Metric                                | Meaning                                       |
| ------------------------------------- | --------------------------------------------- |
| `caddr_grpc_request_count`            | requests by type, status code and method      |
| `caddr_grpc_request_duration_seconds` | unary request latency                         |
| `caddr_grpc_active_streams`           | in-flight streams by method                   |
| `caddr_dedup_hits_total`              | uploads and claims that reused stored content |
| `caddr_transfer_bytes_per_sec`        | transfer rate by direction                    |
| `caddr_gc_runs_total`                 | garbage collection runs by outcome            |
| `caddr_gc_reclaimed_bytes`            | bytes reclaimed by garbage collection         |

## Project layout

```
cmd/server/            server entry point
cli/                   command-line client
internal/
  blob/                S3 operations
  config/              environment configuration
  db/postgres/         queries and embedded schema
  handler/             metrics and health endpoints
  interceptor/         auth, logging and metrics interceptors
  service/object/      ObjectService and garbage collection
  service/ref/         RefService
proto/                 protobuf definitions
configs/               Caddy, Prometheus and S3 setup
scripts/               token, certificate and verification helpers
```

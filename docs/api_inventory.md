# API Inventory

Consolidated inventory of every HTTP endpoint the Boogle Engine exposes, as required by
spec §3.3. It covers the three HTTP services — Ingestion (`:7001`),
Indexing (`:7002`) and Search (`:7003`, behind the gateway) — plus the operational
endpoints (health/status, Swagger UI, pprof) and the CORS policy of the front-facing
API. Which of them the gateway publishes, and with what path translation (none), is in
[`docs/discovery.md`](discovery.md#public-api-internal-endpoints-and-path-translation). The Control Module is a CLI, not an HTTP service: it appears below only as a
consumer.

The three services are three roles of one binary, `cmd/worker` (`DECISIONS.md` #13): a
worker serves the routes of the roles named by its `-roles` flag and answers `404` to the
routes of any other role. The default deployment starts one worker per role on the ports
above; a worker with several roles serves all their routes on its single `-addr` port.

The machine-readable contracts live next to the code:
`api/ingestion/`, `api/indexing/` and `api/search/` each hold a generated
`<role>_swagger.json` / `<role>_swagger.yaml` / `<role>_docs.go` (regenerate all three with
`go generate ./cmd/worker`), and a worker serves the Swagger UI of each of its roles at
`GET /swagger/<role>/`. Error bodies always share the same envelope:
`{"error": "<code>", "message": "<human text>"}`.

## Audience taxonomy

| Audience | Meaning |
|---|---|
| **front-end** | Called by a browser page (through the gateway on `:7003`, the only routes it publishes). |
| **internal** | Called by the Control Module, operators or scripts inside the cluster; never exposed to browsers. Regular pipeline work goes through the shared task list instead (see Notes). |
| **operational** | Health, status, administration, specification or profiling endpoint: used by operators, Docker healthchecks, benchmarks and scripts rather than by the pipeline itself. |

## Endpoint inventory

| Method | Route | Provider | Consumer | Audience | Purpose |
|---|---|---|---|---|---|
| `POST` | `/ingest/{book_id}` | Ingestion `:7001` | Validation/seed scripts, operators (one-off ingestions) | internal | Download one Gutenberg book and store its header + body in the datalake; `200` means fully written, idempotent. |
| `GET` | `/ingest/status/{book_id}` | Ingestion `:7001` | Operators, monitoring | operational | Report whether a book is complete in the datalake (`available`, `404`, or `500` when the datalake cannot be reached). |
| `GET` | `/ingest/list` | Ingestion `:7001` | Control Module (`-discover`), e2e/API scripts | internal, operational | List every complete book in the datalake with its count. |
| `POST` | `/index/update/{book_id}` | Indexing `:7002` | Validation/seed scripts, k6 benchmark, operators (one-off updates) | internal | Index one datalake book into the MongoDB datamart (metadata + inverted index); `200` means published. |
| `POST` | `/index/rebuild` | Indexing `:7002` | Operators (`curl`), benchmark protocol, evidence scripts | operational | Rebuild the whole index atomically from the datalake; cross-replica lease serializes concurrent rebuilds (`409`). |
| `GET` | `/index/status` | Indexing `:7002` | Scripts | internal, operational | Index statistics: `books_indexed`, `last_update`, `index_size_MB`. |
| `GET` | `/search` | Search `:7003` | Front-end (via the gateway), API validation, k6 benchmark, e2e scripts | front-end | Keyword search with AND semantics, author/language/year filters and pagination, ranked by term frequency. |
| `GET` | `/books/{book_id}` | Search `:7003` | Front-end (book detail view), Control Module (`-verify`) | front-end | Metadata of one published book (`404` if unknown or not yet published). |
| `GET` | `/search/filters` | Search `:7003` | Front-end (search form), scripts waiting for the stack | front-end | Distinct language codes and publication years of the published books. |
| `GET` | `/swagger/<role>/` | Every worker, once per assigned role | Developers | operational | Swagger UI of that role; spec served from `/swagger/<role>/doc.json`. Only `/swagger/search/` is published by the gateway. |
| `GET` | `/health/live` | Every worker | Operators | operational | `200` while the process answers HTTP. |
| `GET` | `/health/ready/{role}` | Every worker, per assigned role | Consul check of that role, Docker healthcheck | operational | `200` when every dependency of the role is usable, `503` otherwise (and while draining), `404` for a role the worker does not run; the body lists each check (`DECISIONS.md` #18). |
| `GET` | `/health/ready` | Every worker | Operators | operational | Readiness of all the worker's roles together. |
| `GET` | `/healthz`, `/routing` | Gateway `:8081` (loopback only in compose) | Docker healthcheck, `scripts/trace_discovery.sh` | operational | Gateway liveness; the rendered routing pool of the search instances. |
| `GET` | `/debug/pprof/*` | Any worker (separate `-pprof` port, disabled by default) | Developers | operational | Go runtime profiling endpoints (`net/http/pprof`). |

All routes are registered with Go 1.22 method patterns (`"GET /path"`), so a request
with the wrong method on a known path answers `405 Method Not Allowed` instead of
reaching the handler.

## Ingestion Service (`:7001`)

Internal API for operators, scripts and the Control Module's `-discover`; not reachable from the
front-end. The ingestion workers do their regular work from the shared task list, not through it.

### `POST /ingest/{book_id}` — audience: internal

- **Path parameter:** `book_id` — positive integer (Project Gutenberg ID).
- **Body:** none.
- **Responses:**

| Status | `error` code | Meaning |
|---|---|---|
| `200` | — | Book complete in the datalake. `status` is `downloaded` (this call wrote it) or `available` (already stored); `path` holds its location (`s3://boogle-datalake/books/<id>/` in the shared store, the folder in a local datalake). |
| `400` | `invalid_book_id` | `book_id` is not a positive integer. |
| `404` | `book_unavailable` | Gutenberg has no such book or its text lacks the START/END markers. Permanent: do not retry. |
| `500` | `internal_error` | The datalake could not be written. |
| `503` | `download_failed` | Transient download failure or the ingestion budget (`-ingest-timeout`, 2 min) ran out: retry with backoff. |

- **Semantics:** synchronous (`200` = files fully written, atomic temp+rename), idempotent,
  concurrent calls for the same book are coalesced into one download.
- **Caller behaviour:** allow a timeout above the service budget of 2 min (for example
  150 s); retry only `503 download_failed` with exponential backoff and
  never a `404 book_unavailable`.
- **Example:**

```console
$ curl -X POST http://localhost:7001/ingest/1342
{"book_id":1342,"status":"available","path":"s3://boogle-datalake/books/1342/"}
```

### `GET /ingest/status/{book_id}` — audience: operational

- **Responses:** `200` `{book_id, status:"available"}` when the book is complete ·
  `400 invalid_book_id` · `404 book_not_found` · `500 internal_error` when the datalake
  cannot be reached (a missing book and an unreachable store are never confused).
- Read-only; safe to poll. Because writes are atomic, an ingestion still in progress
  answers `404` until its `POST /ingest/{book_id}` completes.
- The pipeline does not poll it: an ingest task chains the book's index task as soon as the
  book is complete. It exists for operators and external monitoring.

### `GET /ingest/list` — audience: internal, operational

- **Responses:** `200` `{count, books:[…]}` (ascending IDs, never `null`) ·
  `500 internal_error` if the datalake cannot be read.
- Consumed by the Control Module `-discover` mode, and used as the
  Docker healthcheck of the `ingestion` container.

## Indexing Service (`:7002`)

Internal API for operators and scripts; not reachable from the front-end. The indexing workers do
their regular work from the shared task list, not through it.

### `POST /index/update/{book_id}` — audience: internal

- **Path parameter:** `book_id` — positive integer. **Body:** none.
- **Responses:**

| Status | `error` code | Meaning |
|---|---|---|
| `200` | — | `{book_id, index:"updated"}`: metadata and postings are in the published index. |
| `400` | `invalid_book_id` | `book_id` is not a positive integer. |
| `404` | `book_not_found` | The datalake holds no complete copy: ingest first, then index. |
| `500` | `internal_error` | The book could not be read or indexed, or the caller stopped waiting for a free update slot. |

- **Semantics:** synchronous, idempotent (re-indexing replaces the book's metadata and
  postings); at most `-max-concurrent-updates` (default 8) books index at once, the rest
  queue; updates that arrive during a rebuild are written to both the published index and the
  one being built, so the swap never loses them.
- **Caller behaviour:** a timeout of at least 30 s for a typical book (a real novel can
  take longer under load); retry `500` after a
  transient outage, never `404 book_not_found` without ingesting the book first.
- **Example:**

```console
$ curl -X POST http://localhost:7002/index/update/1342
{"book_id":1342,"index":"updated"}
```

### `POST /index/rebuild` — audience: operational

- **Body:** none. **Responses:** `200` `{books_processed, elapsed_time}` ·
  `409 rebuild_in_progress` (another replica holds the lease) ·
  `503 rebuild_interrupted` (budget or disconnect; previous index still published) ·
  `500 internal_error`.
- Builds the next index version aside and publishes it with one write to the version
  pointer; updates during the rebuild reach both versions. Safe to repeat, bounded by
  `-rebuild-timeout` (10 min default).

### `GET /index/status` — audience: internal, operational

- **Responses:** `200` `{books_indexed, last_update, index_size_MB}`.
- Used as the Docker healthcheck of the
  `indexing` container, and by scripts to wait until a seed or rebuild has finished.

## Search Service (`:7003`)

Front-facing API. The host port `7003` (`SEARCH_PORT`) is served by the **gateway** (nginx
with consul-template), which load-balances (`least_conn`) across the search instances whose
readiness check passes in Consul (`docs/discovery.md`); the requests below therefore reach a
search instance through the gateway, which adds `X-Request-ID`, and the instance answers with
`X-Served-By: <node>`. With no ready instance the gateway answers `503 no_ready_instance`.

### `GET /search` — audience: front-end

- **Query parameters:**

| Param | Required | Rule |
|---|---|---|
| `q` | yes | Keywords; AND semantics over all words (max 10 distinct words). |
| `author` | no | Case-insensitive partial match. |
| `language` | no | ISO 639 code, case-insensitive exact match. |
| `year` | no | Exact publication year, 1–9999. |
| `offset` | no | ≥ 0, default `0`. |
| `limit` | no | 1–100, default `20`. |

- **Responses:** `200` `{query, filters, total, offset, limit, results:[…]}` (ranked by
  summed term frequency, ties by ascending `book_id`; `results` is `[]`, never `null`) ·
  `400 missing_parameter` (`q` absent) · `400 invalid_parameter` (no word in `q`, more
  than 10 distinct words, or malformed `year`/`offset`/`limit`) · `500 internal_error` ·
  `503 index_not_loaded` (Design A instance still loading its first snapshot; the gateway retries it
  on another instance).
  A query made only of stop words returns `200` with an empty page.
- **Example:**

```console
$ curl "http://localhost:7003/search?q=adventure&limit=1"
{"query":"adventure","filters":{},"total":160,"offset":0,"limit":1,"results":[{"book_id":169,"title":"The Well at the World's End: A Tale","author":"William Morris","language":"en","year":1994}]}
```

### `GET /books/{book_id}` — audience: front-end

- **Responses:** `200` book metadata · `400 invalid_book_id` ·
  `404 book_not_found` (unknown or not yet published) · `500 internal_error` ·
  `503 index_not_loaded` (Design A instance still loading its first snapshot; the gateway retries it
  on another instance).
- Read-only; also consumed by the Control Module `-verify` mode.

### `GET /search/filters` — audience: front-end, operational

- **Responses:** `200` `{languages:[…], years:[…]}` (sorted, empty arrays when nothing
  is published) · `500 internal_error` · `503 index_not_loaded` (as above).
- Populates the front-end filter form.

## Operational endpoints

| Endpoint | Where | Purpose |
|---|---|---|
| `GET /health/ready/{role}` | Every worker | Role readiness: Consul check of the role and Compose healthcheck (`wget http://127.0.0.1:<port>/health/ready/<role>`). |
| `GET /health/live` | Every worker | Process liveness. |
| `GET /healthz` | Gateway `:8081` | Compose healthcheck of the gateway. |
| `GET /swagger/<role>/` + `/swagger/<role>/doc.json` | Every worker, per assigned role | Swagger UI and generated OpenAPI document (source specs in `api/<role>/`). |
| `GET /debug/pprof/*` | Any worker, separate port (`-pprof`, e.g. `:7012`; empty disables it) | CPU/heap/goroutine profiles; deliberately bound to its own listener so profiling never shares the API's timeouts. |
| `POST /index/rebuild` | Indexing `:7002` | Administrative rebuild of the whole index (see above). |
| `mongosh ping` | MongoDB `:27017` | Compose healthcheck of the datamart (`db.adminCommand('ping').ok`). |

## CORS statement (Search Service, spec §3.3)

Only the Search Service answers browser cross-origin requests; the internal Ingestion
and Indexing APIs are never exposed to pages. The policy wraps only the search routes
(`/search`, `/search/…`, `/books/…`), so it holds even on a worker that also runs the
ingestion or indexing role.

- **Configuration:** environment variable `CORS_ALLOWED_ORIGIN` — `*` (default; unset or
  blank also falls back to `*`) or a comma-separated list of origins such as
  `https://boogle.example.com,http://localhost:5173`. An unparseable value makes the
  service **fail at start-up** instead of silently blocking the front-end.
- **Allowed methods/headers:** `GET, HEAD, OPTIONS` and `Content-Type`.
- **Preflight:** `OPTIONS` carrying `Origin` + `Access-Control-Request-Method` is
  answered by the middleware with `204` (plus `Access-Control-Max-Age: 600`); from an
  origin outside the list it gets `403 origin_not_allowed`.
- **Simple responses:** every answer to an allowed origin — errors included — carries
  `Access-Control-Allow-Origin` (the request's own origin when an explicit list is
  configured, together with `Vary: Origin`). Requests from other origins are served
  without CORS headers, so the browser withholds the body.
- **Credentials:** never allowed; the policy never sends
  `Access-Control-Allow-Credentials`. The API is public and read-only.

## Notes

- **One non-HTTP interaction: the shared task list.** Regular ingestion and indexing work does
  not go through the endpoints above. The Control Module writes ingest tasks into the `tasks`
  collection of the MongoDB datamart, and the workers claim them there with a lease and a
  fencing token, chain the index task and record the result (`DECISIONS.md` #16). The task
  document, its states and the claim rules are specified in
  [`docs/architecture.md`](architecture.md#coordination-the-shared-task-list) and the run
  semantics in [`docs/control.md`](control.md). There is no message broker and no
  shared-memory region. The endpoints above stay for one-off requests, `-discover` and
  `-verify`.
- The **Control Module** (`cmd/control`) is an on-demand CLI, not an HTTP provider: it
  consumes only `GET /ingest/list` (`-discover`) and `GET /books/{book_id}` (`-verify`), and
  otherwise talks to the task list in MongoDB.
- **Ports:** Ingestion `7001`, Indexing `7002`, Search replicas `7003` (container-side),
  gateway `7003` on the host (`SEARCH_PORT`) and its internal `8081` on `127.0.0.1`
  (`GATEWAY_ADMIN_PORT`), Consul `8500` on `127.0.0.1` (`CONSUL_PORT`), MongoDB `27017`,
  Garage S3 API `3900` (`GARAGE_PORT`); all overridable
  through `.env` (see `.env.example`).
- The **e2e and validation scripts** (`scripts/e2e_control.sh`, `scripts/e2e_compose.sh`,
  `scripts/api_validation.sh`) and the load benchmarks under `test/load/` exercise these
  same endpoints as external consumers; the outputs of official runs are stored in
  `results/<run_id>/`, one folder per run.

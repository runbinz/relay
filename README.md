# Relay

Relay is a Go HTTP service for submitting and looking up background jobs. Each submission gets a unique ID and starts with the status `queued`. Jobs stay queued in memory for the lifetime of the server process. Restarting the server clears them.

## Run locally

With Go 1.27.1 or later installed, run this command from the repository root.

```sh
go run ./cmd/api
```

The server listens on port 8080. From another terminal, submit a job with a type and a JSON payload.

```sh
curl -i http://localhost:8080/jobs \
  -H 'Content-Type: application/json' \
  -d '{"type":"send_email","payload":{"recipient":"user@example.com"}}'
```

Relay returns `201 Created` with the job ID, type, payload, status, and timestamps. Copy the `id` from the response and substitute it for `JOB_ID` to retrieve the same job.

```sh
curl http://localhost:8080/jobs/JOB_ID
```

## API

| Method | Path | Response |
| --- | --- | --- |
| GET | `/health` | `200` with `{"status":"ok"}` |
| POST | `/jobs` | `201` with the created job |
| GET | `/jobs/{id}` | `200` with the matching job |
| GET | `/jobs` | `200` with a JSON array, oldest first, sorted by ID when creation times match |

A malformed submission returns `400` with `{"error":"invalid JSON"}`. Looking up an unknown job ID returns `404` with `{"error":"job not found"}`.

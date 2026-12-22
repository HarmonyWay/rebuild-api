# HTTP API: initial transport

Run `make run` from the repository root, then call:

```sh
curl http://localhost:8080/api/v1/health
```

`HTTP_ADDR` defaults to `:8080`. Startup loads the root `.env` and local
`.env` without overriding existing environment variables. No LLM key is needed
for this initial server: it does not yet invoke the provider.

## Routes

| Route | Success | Purpose |
| --- | --- | --- |
| `GET /api/v1/health` | `200 {"status":"ok"}` | Process liveness, not database/provider readiness |
| `POST /api/v1/plans/generate` | `202 {"id":"…","status":"queued"}` | Enqueue generation from saved questionnaire answers |
| `GET /api/v1/plans/current` | `200` with plan view | Poll the authenticated user's current plan |

The plan routes currently return `503 {"error":"auth_unavailable"}` in
the executable. Their handlers and service interfaces are implemented and tested;
authentication, questionnaire rules, PostgreSQL persistence, and worker execution
are not connected. They are not yet an end-to-end generation feature.

## Contract for frontend and service integration

Generation accepts no client blueprint, user ID, or subscription flag. The
service must load validated answers and derive constraints on the server.
Verified authentication supplies identity; arbitrary user headers are ignored.
Enqueue must atomically prevent duplicate active jobs for the same user.

Plan status follows `queued` → `generating` → `ready` or `failed`.
Queued/generating responses include `Retry-After: 2` seconds. Poll with increasing
delays on the frontend. A ready view may contain `content` with `summary` and
`haircut`, `skincare`, `wardrobe` sections, each with `teaser` and optional
`image_ids`. The explicit free projection excludes paid details and habits.
The free habit recommendation and subscription-aware paid view remain to be designed.

Errors use `{"error":"code"}`: `401 unauthorized`, `404 plan_not_found`,
`409 generation_in_progress`, `503 auth_unavailable` / `plans_unavailable`,
and `500 internal_error`. Raw provider errors are never returned by the handlers.
Failed plans may expose a safe `error_code` selected by the service.
Responses are marked `Cache-Control: no-store`.

## Next implementation slice

Connect verified identity and a PostgreSQL-backed service with a bounded worker
pool calling `llm.PlanGenerator`. Add questionnaire validation and deterministic
blueprints, rate limits, cookie CSRF protection, and configured CORS before exposing
generation publicly. Keep payment entitlement checks on the server.

For UI sketches, start with questionnaire, waiting, free result, and retry/error
states. Paid details and habit tracking can follow after the free flow works.

# HTTP API

Base path: `/api/v1`. Requests and responses are JSON. Request bodies need
`Content-Type: application/json` and must hold exactly one JSON value (16 KB at most).

Errors always look like `{"error": "<code>"}`. The frontend maps codes to Russian
text; raw internal errors are never returned.

## Authentication

The session lives in the `rebuild_session` cookie (`HttpOnly`, `SameSite=Lax`).
Send requests with credentials (`fetch(..., {credentials: "include"})`).
The session lasts 30 days from the last activity and is renewed by the server.

| Route | Body | Success | Errors |
| --- | --- | --- | --- |
| `POST /auth/register` | `{"email","password"}` | `201` user | `400 invalid_email`, `400 invalid_password`, `409 email_taken`, `429` |
| `POST /auth/login` | `{"email","password"}` | `200` user | `401 invalid_credentials`, `429` |
| `POST /auth/logout` | — | `204` | `500` (cookie kept, retry) |
| `GET /me` | — | `200` user | `401 unauthorized` |

User: `{"id", "email", "created_at"}`. Password: 8–72 characters. Login and
register allow 10 attempts per minute per IP.

Every route below marked 🔒 answers `401 unauthorized` without a session.

## Questionnaire

### `GET /questionnaire/schema`

Public. The questions to render, in order:

```json
{
  "version": 1,
  "questions": [
    {
      "key": "goals", "section": "about", "type": "multi", "max_selected": 3,
      "title": "Чего хотите добиться?", "hint": "Выберите до трёх целей",
      "options": [{"value": "neat_look", "label": "Выглядеть аккуратнее каждый день"}]
    },
    {
      "key": "pregnant_or_nursing", "section": "skin", "type": "boolean",
      "title": "Вы беременны или кормите грудью?",
      "show_if": {"key": "gender", "equals": "female"}
    }
  ]
}
```

- `type`: `single` (one option), `multi` (one or more), `boolean` (yes/no).
- In a `multi` question the option `none` excludes the others.
- `show_if`: show the question only when the other answer equals the value.
  Answers to hidden questions are ignored.
- `section`: `about`, `hair`, `skin`, `style`, for grouping into steps.

### `PUT /questionnaire` 🔒

Saves the answers (a new submission each time). The body has one field per
question key: a string for `single`, an array for `multi`, `true`/`false` for `boolean`.

```json
{
  "gender": "male", "age_range": "25_34", "goals": ["neat_look", "work_image"],
  "face_shape": "oval", "hair_length": "short", "hair_texture": "straight",
  "hair_density": "medium", "styling_time": "quick", "skin_type": "combination",
  "skin_sensitive": false, "skin_concerns": ["blackheads"], "skin_conditions": ["none"],
  "style_goal": "smart_casual", "climate": "temperate", "budget": "medium"
}
```

`200` returns the saved answers (same shape as `GET`). Invalid answers return
`400` with an error per field:

```json
{"error": "invalid_answers", "fields": {"face_shape": "required", "goals": "too_many"}}
```

Field codes: `required`, `invalid_option`, `too_many`, `duplicate`, `none_with_others`.

### `GET /questionnaire` 🔒

The latest answers: `{"schema_version", "answers", "created_at", "outdated"}`.
`outdated: true` means the questionnaire changed since; ask the user to fill it
in again. `404 questionnaire_not_found` if never answered.

## Plans

### `POST /plans/generate` 🔒

Queues a plan from the latest answers and returns at once:
`202 {"id", "status": "queued", "created_at"}` with `Retry-After: 2`.

| Error | Meaning |
| --- | --- |
| `409 questionnaire_required` | No answers yet, or they are outdated |
| `409 generation_in_progress` | A plan is already being generated |
| `429 generation_limit_reached` | 3 plans in 24 hours already (failed ones do not count) |

### `GET /plans/current` 🔒

The latest plan. Poll it while `status` is `queued` or `generating`
(the response then has `Retry-After: 2`; back off 2 → 5 → 10 s).
Generation usually takes 20–60 seconds.

```json
{
  "id": "…", "status": "ready", "created_at": "…",
  "content": {
    "summary": "…",
    "haircut":  {"teaser": "…", "image_ids": []},
    "skincare": {"teaser": "…"},
    "wardrobe": {"teaser": "…"},
    "habit": {"key": "skincare_am", "title": "…", "description": "…"}
  }
}
```

- `status`: `queued` → `generating` → `ready` or `failed`.
- `content` is present only when `ready`. It is the free part of the plan: the
  summary, one tip per area and one habit. Paid details are not sent until
  subscriptions exist.
- `failed` has `error_code: "generation_failed"`; offer to try again
  (`POST /plans/generate`).
- `404 plan_not_found` if the user has never generated a plan.

Personal responses carry `Cache-Control: no-store`.

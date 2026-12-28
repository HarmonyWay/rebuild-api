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
| `POST /auth/register` | `{"email","password","timezone"}` | `201` user | `400 invalid_email`, `400 invalid_password`, `409 email_taken`, `429` |
| `POST /auth/login` | `{"email","password","timezone"}` | `200` user | `401 invalid_credentials`, `429` |
| `POST /auth/logout` | — | `204` | `500` (cookie kept, retry) |
| `GET /me` | — | `200` user | `401 unauthorized` |
| `PATCH /me` | `{"timezone"}` | `200` user | `400 invalid_timezone`, `401` |

User: `{"id", "email", "timezone", "created_at"}`. Password: 8–72 characters.
Login and register allow 10 attempts per minute per IP.

### Time zone

The server tells the user's local date (for check-ins) and, later, local
time (for reminders) from their IANA time zone, such as `Europe/Moscow`.
Always send the browser's zone:

```js
const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
```

- Send it in `register` and `login`. An unknown zone never blocks them:
  register falls back to `Europe/Moscow`, login keeps the stored zone.
- When the app opens with an existing session, compare it with `timezone`
  from `GET /me` and send `PATCH /me {"timezone"}` if it differs (the user
  moved or travels).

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

## Habit check-ins

Habits come from the user's latest **ready** plan; a newer plan still
generating does not take them away. A day is pinned to the plan of its first
check-in: a plan that becomes ready later that day takes over tomorrow, so
`habits` and `today.completed` in `GET /checkins` always belong to one plan. Open to every user with a plan for now
(later: subscribers only, answered with `403 subscription_required`).

Days are the user's local days, from their stored time zone (see
"Time zone" above). Only today can be checked in; the client sends no date.

### `PUT /checkins/today` 🔒

Saves today's check-in, replacing an earlier one the same day. Send the full
list of habits done today; habits not listed count as not done.

```json
{"completed": ["skincare_am", "spf"], "note": "необязательная заметка"}
```

`200 {"date", "completed": [...], "note", "updated_at"}`.

| Error | Meaning |
| --- | --- |
| `400 unknown_habit` | A key is not a habit of the current plan |
| `400 duplicate_habit` | A key is listed twice |
| `400 note_too_long` | Note over 500 characters |
| `409 plan_required` | The user has no ready plan |
| `409 day_closed` | A later day is already checked in (the time zone moved back, e.g. after a flight west); show "today is already done" |

### `GET /checkins` 🔒

Everything the tracker screen needs. `date` in the response is the user's today.

```json
{
  "date": "2026-12-25",
  "habits": [{"key": "skincare_am", "title": "…", "description": "…", "frequency": "daily_morning"}],
  "today": {"date": "2026-12-25", "completed": ["skincare_am"], "note": "", "updated_at": "…"},
  "streak": {"current": 3, "longest": 7},
  "history": [{"date": "2026-11-26", "completed": 0, "total": 0}, {"date": "2026-12-25", "completed": 1, "total": 3}]
}
```

- `today` is `null` until the user checks in today.
- A day counts towards the streak when at least one habit is done.
  `current` still includes yesterday's run while today is not over.
- `history` has exactly 30 days, oldest first, ending with `date`.
  `total: 0` means no check-in that day.
- Errors: `409 plan_required`.

## Admin metrics

### `GET /admin/metrics?from=YYYY-MM-DD&to=YYYY-MM-DD` 🔒 admin

Funnel and retention of users who registered on the UTC dates `from`..`to`
(inclusive, at most 366 days; the last 8 weeks by default). Only accounts
whose ids are in `ADMIN_USER_IDS` may open it (`403 forbidden` otherwise);
accounts matching `METRICS_EXCLUDE` are left out.

```json
{
  "from": "2026-11-02", "to": "2026-12-27",
  "funnel": {
    "registered": 120,
    "questionnaire": {"users": 90, "rate": 0.75},
    "plan_ready":    {"users": 80, "rate": 0.667},
    "first_checkin": {"users": 50, "rate": 0.417},
    "active_day7":   {"eligible": 70, "users": 21, "rate": 0.3},
    "paid": null
  },
  "cohorts": [
    {"week": "2026-11-02", "users": 30,
     "plan_ready": {"users": 22, "rate": 0.733}, "first_checkin": {"users": 15, "rate": 0.5},
     "week1": {"eligible": 30, "users": 9, "rate": 0.3},
     "week2": {"eligible": 30, "users": 6, "rate": 0.2},
     "week4": {"eligible": 0, "users": 0, "rate": null}}
  ],
  "generation": {"ready": 85, "failed": 3, "in_progress": 1, "failure_rate": 0.034, "median_seconds": 41.5}
}
```

- Rates are shares from 0 to 1, of `registered` (funnel) or of the cohort.
- Days count from registration in the user's time zone; day 0 is the
  registration day. A user is **active** on a day with at least one habit done.
- Retention windows: `week1` (= `active_day7`) days 7–13, `week2` 14–20,
  `week4` 28–34. Only users for whom the window is over count (`eligible`);
  `rate: null` means the cohort is too young yet, not 0%.
- Cohorts are registration weeks, Monday to Sunday, oldest first.
- `generation` covers plans created in the period; `failure_rate` is failed
  of finished, `median_seconds` the median generation time of ready plans.
- `paid` stays `null` until payments exist.
- Errors: `400 invalid_date`, `400 invalid_range`, `401`, `403 forbidden`.

Personal responses carry `Cache-Control: no-store`.
